package game

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrGameNotFound         = errors.New("game not found")
	ErrGameStarted          = errors.New("game already started")
	ErrGameStarting         = errors.New("game already starting")
	ErrGameNotStarting      = errors.New("game not starting")
	ErrGameNotStarted       = errors.New("game not started")
	ErrWrongPhase           = errors.New("game not in phase")
	ErrNotPlayerTurn        = errors.New("not player's turn")
	ErrPlayersChanged       = errors.New("player count changed")
	ErrCardNotFound         = errors.New("card not found")
	ErrFieldNotOwned        = errors.New("field does not belong to player")
	ErrFieldBeanMismatch    = errors.New("bean does not match field")
	ErrNotEnoughCardsToDraw = errors.New("not enough cards in deck to draw")
	ErrSelfTrade            = errors.New("cannot trade with self")
	ErrInvalidTrade         = errors.New("invalid trade")
	ErrTradePending         = errors.New("trade already pending")
	ErrRecipientNotFound    = errors.New("recipient not found")
	ErrTradeNotFound        = errors.New("trade not found")
	ErrNotTradeRecipient    = errors.New("not trade recipient")
	ErrTradeNotPending      = errors.New("trade is not pending")
	ErrThirdPhaseIncomplete = errors.New("phase 3 is not complete")
	ErrFieldEmpty           = errors.New("field is empty")
	ErrInvalidHarvest       = errors.New("invalid harvest")
	ErrPlayerNotFound       = errors.New("player not found")
)

type DBTX interface {
	ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
}

type Store struct {
	db *sql.DB
	q  DBTX
}

func NewStore(db *sql.DB) *Store { return &Store{db: db, q: db} }

func (s *Store) WithTx(ctx context.Context, fn func(tx *Store) error) (err error) {
	sqlTx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = sqlTx.Rollback()
			panic(p)
		}
		if err != nil {
			if rbErr := sqlTx.Rollback(); rbErr != nil {
				err = errors.Join(err, rbErr)
			}
		}
	}()

	if err = fn(&Store{q: sqlTx}); err != nil {
		return err
	}
	return sqlTx.Commit()
}

func (s *Store) GetPlayerFirstCard(ctx context.Context, gameId, playerId uint64) (*Card, error) {
	var (
		card        Card
		position    sql.NullInt64
		playerIdCol sql.NullInt64
		fieldId     sql.NullInt64
	)

	err := s.q.QueryRowContext(ctx, `
		SELECT
			id,
			game_id,
			bean_id,
			location,
			position,
			player_id,
			field_id
		FROM cards
		WHERE game_id = $1 AND player_id = $2 AND location = $3
		ORDER BY position
		LIMIT 1
	`, gameId, playerId, LocationHand).Scan(
		&card.Id,
		&card.GameId,
		&card.BeanId,
		&card.Location,
		&position,
		&playerIdCol,
		&fieldId,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCardNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get player first card: %w", err)
	}

	if position.Valid {
		p := uint16(position.Int64)
		card.Position = &p
	}
	if playerIdCol.Valid {
		p := uint64(playerIdCol.Int64)
		card.PlayerId = &p
	}
	if fieldId.Valid {
		f := uint64(fieldId.Int64)
		card.FieldId = &f
	}

	return &card, nil
}

func (s *Store) DrawCards(ctx context.Context, gameId, playerId uint64, count uint16, location Location) error {
	if count == 0 {
		return nil
	}

	return s.WithTx(ctx, func(tx *Store) error {
		return tx.drawCards(ctx, gameId, playerId, count, location)
	})
}

func (s *Store) drawCards(ctx context.Context, gameId, playerId uint64, count uint16, location Location) error {
	if count == 0 {
		return nil
	}

	var startPosition int64
	if location == LocationHand {
		if err := s.q.QueryRowContext(ctx, `
			SELECT COALESCE(MAX(position) + 1, 0)
			FROM cards
			WHERE game_id = $1 AND player_id = $2 AND location = $3
		`, gameId, playerId, LocationHand).Scan(&startPosition); err != nil {
			return fmt.Errorf("find hand end: %w", err)
		}
	}

	rows, err := s.q.QueryContext(ctx, `
		SELECT id
		FROM cards
		WHERE game_id = $1 AND location = $2
		ORDER BY position, id
		LIMIT $3
		FOR UPDATE
	`, gameId, LocationDraw, count)
	if err != nil {
		return fmt.Errorf("select cards to draw: %w", err)
	}

	var cardIds []uint64
	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fmt.Errorf("scan card to draw: %w", err)
		}
		cardIds = append(cardIds, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return fmt.Errorf("iterate cards to draw: %w", err)
	}

	if len(cardIds) < int(count) {
		return ErrNotEnoughCardsToDraw
	}

	for i, cardId := range cardIds {
		var position any
		if location == LocationHand {
			position = startPosition + int64(i)
		}

		if _, err := s.q.ExecContext(ctx, `
			UPDATE cards
			SET location = $2, player_id = $3, position = $4
			WHERE id = $1
		`, cardId, location, playerId, position); err != nil {
			return fmt.Errorf("draw card: %w", err)
		}
	}

	return nil
}

func (s *Store) PlaceCardInField(ctx context.Context, cardId, fieldId uint64) error {
	var owned bool
	if err := s.q.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM cards
			JOIN fields ON fields.id = $2
			WHERE cards.id = $1
				AND fields.player_id = cards.player_id
				AND fields.game_id = cards.game_id
		)
	`, cardId, fieldId).Scan(&owned); err != nil {
		return fmt.Errorf("check field ownership: %w", err)
	}
	if !owned {
		return ErrFieldNotOwned
	}

	result, err := s.q.ExecContext(ctx, `
		WITH placed AS (
			UPDATE cards
			SET location = $2, position = NULL, field_id = $3
			WHERE id = $1
			RETURNING bean_id, game_id
		),
		field_set AS (
			UPDATE fields
			SET bean_id = placed.bean_id
			FROM placed
			WHERE fields.id = $3
		)
		UPDATE games
		SET revision = revision + 1
		FROM placed
		WHERE games.id = placed.game_id
	`, cardId, LocationField, fieldId)
	if err != nil {
		return fmt.Errorf("place card in field: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("place card in field rows affected: %w", err)
	}
	if affected == 0 {
		return ErrCardNotFound
	}

	return nil
}

func (s *Store) IsPlayerTurn(ctx context.Context, gameId, playerId uint64) (bool, error) {
	var isTurn bool
	err := s.q.QueryRowContext(ctx, `
		SELECT games.current_seat = games_players.seat
		FROM games
		JOIN games_players ON games_players.game_id = games.id
		WHERE games.id = $1 AND games_players.player_id = $2
	`, gameId, playerId).Scan(&isTurn)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check player turn: %w", err)
	}

	return isTurn, nil
}

func (s *Store) PlantTradeCard(ctx context.Context, gameId, playerId, cardId, fieldId uint64) error {
	return s.WithTx(ctx, func(tx *Store) error {
		var fieldBeanId sql.NullInt64
		err := tx.q.QueryRowContext(ctx, `
			SELECT bean_id
			FROM fields
			WHERE id = $1 AND game_id = $2 AND player_id = $3
			FOR UPDATE
		`, fieldId, gameId, playerId).Scan(&fieldBeanId)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrFieldNotOwned
		}
		if err != nil {
			return fmt.Errorf("get field: %w", err)
		}

		var cardBeanId uint16
		err = tx.q.QueryRowContext(ctx, `
			SELECT bean_id
			FROM cards
			WHERE id = $1 AND game_id = $2 AND player_id = $3 AND location = $4
			FOR UPDATE
		`, cardId, gameId, playerId, LocationPlantTrade).Scan(&cardBeanId)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCardNotFound
		}
		if err != nil {
			return fmt.Errorf("get plant trade card: %w", err)
		}

		if fieldBeanId.Valid && uint16(fieldBeanId.Int64) != cardBeanId {
			// TODO: discard/harvest a field before planting.
			return ErrFieldBeanMismatch
		}

		if _, err := tx.q.ExecContext(ctx, `
			UPDATE cards
			SET location = $2, position = NULL, field_id = $3
			WHERE id = $1
		`, cardId, LocationField, fieldId); err != nil {
			return fmt.Errorf("plant trade card: %w", err)
		}

		if !fieldBeanId.Valid {
			if _, err := tx.q.ExecContext(ctx, `
				UPDATE fields
				SET bean_id = $2
				WHERE id = $1
			`, fieldId, cardBeanId); err != nil {
				return fmt.Errorf("set field bean: %w", err)
			}
		}

		if _, err := tx.q.ExecContext(ctx, `
			UPDATE games
			SET revision = revision + 1
			WHERE id = $1
		`, gameId); err != nil {
			return fmt.Errorf("bump game revision: %w", err)
		}

		return nil
	})
}

func (s *Store) CreateTrade(ctx context.Context, gameId, proposerId, recipientId uint64, giveCardIds []uint64, receiveCards []TradeCardPlant) (*Trade, error) {
	var created *Trade

	err := s.WithTx(ctx, func(tx *Store) error {
		var (
			state       State
			phase       Phase
			currentSeat uint16
		)
		err := tx.q.QueryRowContext(ctx, `
			SELECT state, current_phase, current_seat
			FROM games
			WHERE id = $1
			FOR UPDATE
		`, gameId).Scan(&state, &phase, &currentSeat)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrGameNotFound
		}
		if err != nil {
			return fmt.Errorf("lock game for trade: %w", err)
		}
		if state != StateStarted {
			return ErrGameNotStarted
		}
		if phase != PhaseDrawTradePlant {
			return ErrWrongPhase
		}

		var proposerSeat uint16
		err = tx.q.QueryRowContext(ctx, `
			SELECT seat
			FROM games_players
			WHERE game_id = $1 AND player_id = $2
		`, gameId, proposerId).Scan(&proposerSeat)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotPlayerTurn
		}
		if err != nil {
			return fmt.Errorf("get trade proposer seat: %w", err)
		}
		if proposerSeat != currentSeat {
			return ErrNotPlayerTurn
		}

		if proposerId == recipientId {
			return ErrSelfTrade
		}

		var recipientExists bool
		if err := tx.q.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM games_players
				WHERE game_id = $1 AND player_id = $2
			)
		`, gameId, recipientId).Scan(&recipientExists); err != nil {
			return fmt.Errorf("check trade recipient: %w", err)
		}
		if !recipientExists {
			return ErrRecipientNotFound
		}

		var pending bool
		if err := tx.q.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM trades
				WHERE game_id = $1 AND status = 'pending'
			)
		`, gameId).Scan(&pending); err != nil {
			return fmt.Errorf("check pending trade: %w", err)
		}
		if pending {
			return ErrTradePending
		}

		give := make([]TradeCard, 0, len(giveCardIds))
		for _, cardId := range giveCardIds {
			var beanId uint16
			err := tx.q.QueryRowContext(ctx, `
				SELECT bean_id
				FROM cards
				WHERE id = $1
					AND game_id = $2
					AND player_id = $3
					AND location IN ($4, $5)
				FOR UPDATE
			`, cardId, gameId, proposerId, LocationHand, LocationPlantTrade).Scan(&beanId)
			if errors.Is(err, sql.ErrNoRows) {
				return ErrCardNotFound
			}
			if err != nil {
				return fmt.Errorf("get trade give card: %w", err)
			}
			give = append(give, TradeCard{CardId: cardId, BeanId: beanId})
		}

		receive := make([]RequestedTradeCard, 0, len(receiveCards))
		fieldBeans := make(map[uint64]sql.NullInt64)
		for _, card := range receiveCards {
			var beanId uint16
			err := tx.q.QueryRowContext(ctx, `
				SELECT bean_id
				FROM cards
				WHERE id = $1
					AND game_id = $2
					AND player_id = $3
					AND location = $4
				FOR UPDATE
			`, card.CardId, gameId, recipientId, LocationHand).Scan(&beanId)
			if errors.Is(err, sql.ErrNoRows) {
				return ErrCardNotFound
			}
			if err != nil {
				return fmt.Errorf("get trade receive card: %w", err)
			}

			fieldBean, ok := fieldBeans[card.PlantFieldId]
			if !ok {
				err := tx.q.QueryRowContext(ctx, `
					SELECT bean_id
					FROM fields
					WHERE id = $1 AND game_id = $2 AND player_id = $3
					FOR UPDATE
				`, card.PlantFieldId, gameId, proposerId).Scan(&fieldBean)
				if errors.Is(err, sql.ErrNoRows) {
					return ErrFieldNotOwned
				}
				if err != nil {
					return fmt.Errorf("get trade plant field: %w", err)
				}
			}

			if fieldBean.Valid && uint16(fieldBean.Int64) != beanId {
				return ErrFieldBeanMismatch
			}
			if !fieldBean.Valid {
				fieldBean = sql.NullInt64{Int64: int64(beanId), Valid: true}
			}
			fieldBeans[card.PlantFieldId] = fieldBean

			receive = append(receive, RequestedTradeCard{
				CardId:       card.CardId,
				BeanId:       beanId,
				PlantFieldId: card.PlantFieldId,
			})
		}

		var trade Trade
		if err := tx.q.QueryRowContext(ctx, `
			INSERT INTO trades (game_id, proposer_player_id, recipient_player_id)
			VALUES ($1, $2, $3)
			RETURNING id, game_id, proposer_player_id, recipient_player_id, status
		`, gameId, proposerId, recipientId).Scan(
			&trade.Id,
			&trade.GameId,
			&trade.ProposerPlayerId,
			&trade.RecipientPlayerId,
			&trade.Status,
		); err != nil {
			return fmt.Errorf("insert trade: %w", err)
		}

		for _, card := range give {
			if _, err := tx.q.ExecContext(ctx, `
				INSERT INTO trade_cards (trade_id, card_id, direction)
				VALUES ($1, $2, 'give')
			`, trade.Id, card.CardId); err != nil {
				return fmt.Errorf("insert trade give card: %w", err)
			}
		}
		for _, card := range receive {
			if _, err := tx.q.ExecContext(ctx, `
				INSERT INTO trade_cards (trade_id, card_id, direction, plant_field_id)
				VALUES ($1, $2, 'receive', $3)
			`, trade.Id, card.CardId, card.PlantFieldId); err != nil {
				return fmt.Errorf("insert trade receive card: %w", err)
			}
		}

		trade.Give = give
		trade.Receive = receive
		created = &trade
		return nil
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Store) DenyTrade(ctx context.Context, gameId, tradeId, playerId uint64) (*Trade, error) {
	var trade Trade
	err := s.db.QueryRowContext(ctx, `
		SELECT id, game_id, proposer_player_id, recipient_player_id, status
		FROM trades
		WHERE id = $1 AND game_id = $2
	`, tradeId, gameId).Scan(
		&trade.Id,
		&trade.GameId,
		&trade.ProposerPlayerId,
		&trade.RecipientPlayerId,
		&trade.Status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTradeNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get trade to deny: %w", err)
	}
	if trade.RecipientPlayerId != playerId {
		return nil, ErrNotTradeRecipient
	}
	if trade.Status != "pending" {
		return nil, ErrTradeNotPending
	}

	result, err := s.db.ExecContext(ctx, `
		UPDATE trades
		SET status = 'rejected'
		WHERE id = $1
			AND game_id = $2
			AND recipient_player_id = $3
			AND status = 'pending'
	`, tradeId, gameId, playerId)
	if err != nil {
		return nil, fmt.Errorf("deny trade: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("deny trade rows affected: %w", err)
	}
	if affected == 0 {
		return nil, ErrTradeNotPending
	}

	trade.Status = "rejected"
	return &trade, nil
}

func (s *Store) AcceptTrade(ctx context.Context, gameId, tradeId, playerId uint64, plantCards []TradeCardPlant) (*Trade, error) {
	var accepted *Trade

	err := s.WithTx(ctx, func(tx *Store) error {
		var trade Trade
		err := tx.q.QueryRowContext(ctx, `
			SELECT id, game_id, proposer_player_id, recipient_player_id, status
			FROM trades
			WHERE id = $1 AND game_id = $2
		`, tradeId, gameId).Scan(
			&trade.Id,
			&trade.GameId,
			&trade.ProposerPlayerId,
			&trade.RecipientPlayerId,
			&trade.Status,
		)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTradeNotFound
		}
		if err != nil {
			return fmt.Errorf("get trade to accept: %w", err)
		}
		if trade.RecipientPlayerId != playerId {
			return ErrNotTradeRecipient
		}
		if trade.Status != "pending" {
			return ErrTradeNotPending
		}

		type tradeCardRow struct {
			cardId       uint64
			beanId       uint16
			direction    string
			plantFieldId sql.NullInt64
		}

		rows, err := tx.q.QueryContext(ctx, `
			SELECT trade_cards.card_id, cards.bean_id, trade_cards.direction, trade_cards.plant_field_id
			FROM trade_cards
			JOIN cards ON cards.id = trade_cards.card_id
			WHERE trade_cards.trade_id = $1
		`, trade.Id)
		if err != nil {
			return fmt.Errorf("list trade cards to accept: %w", err)
		}

		var (
			give    []tradeCardRow
			receive []tradeCardRow
		)
		for rows.Next() {
			var row tradeCardRow
			if err := rows.Scan(&row.cardId, &row.beanId, &row.direction, &row.plantFieldId); err != nil {
				rows.Close()
				return fmt.Errorf("scan trade card to accept: %w", err)
			}
			switch row.direction {
			case "give":
				give = append(give, row)
			case "receive":
				receive = append(receive, row)
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("iterate trade cards to accept: %w", err)
		}
		rows.Close()

		plantByCard := make(map[uint64]uint64, len(plantCards))
		for _, card := range plantCards {
			plantByCard[card.CardId] = card.PlantFieldId
		}

		type placement struct {
			cardId      uint64
			beanId      uint16
			fieldId     uint64
			newPlayerId uint64
		}

		placements := make([]placement, 0, len(give)+len(receive))
		fieldBeans := make(map[uint64]sql.NullInt64)
		givePlantFields := make(map[uint64]uint64, len(give))
		for _, card := range give {
			fieldId, ok := plantByCard[card.cardId]
			if !ok {
				return ErrInvalidTrade
			}
			delete(plantByCard, card.cardId)
			givePlantFields[card.cardId] = fieldId

			fieldBean, ok := fieldBeans[fieldId]
			if !ok {
				err := tx.q.QueryRowContext(ctx, `
					SELECT bean_id
					FROM fields
					WHERE id = $1 AND game_id = $2 AND player_id = $3
				`, fieldId, gameId, trade.RecipientPlayerId).Scan(&fieldBean)
				if errors.Is(err, sql.ErrNoRows) {
					return ErrFieldNotOwned
				}
				if err != nil {
					return fmt.Errorf("get accepted trade plant field: %w", err)
				}
			}
			if fieldBean.Valid && uint16(fieldBean.Int64) != card.beanId {
				return ErrFieldBeanMismatch
			}
			if !fieldBean.Valid {
				fieldBean = sql.NullInt64{Int64: int64(card.beanId), Valid: true}
			}
			fieldBeans[fieldId] = fieldBean

			placements = append(placements, placement{
				cardId:      card.cardId,
				beanId:      card.beanId,
				fieldId:     fieldId,
				newPlayerId: trade.RecipientPlayerId,
			})
		}
		if len(plantByCard) != 0 {
			return ErrInvalidTrade
		}

		for _, card := range receive {
			if !card.plantFieldId.Valid {
				return ErrInvalidTrade
			}
			placements = append(placements, placement{
				cardId:      card.cardId,
				beanId:      card.beanId,
				fieldId:     uint64(card.plantFieldId.Int64),
				newPlayerId: trade.ProposerPlayerId,
			})
		}

		for _, card := range placements {
			result, err := tx.q.ExecContext(ctx, `
				UPDATE cards
				SET location = $2, position = NULL, player_id = $3, field_id = $4
				WHERE id = $1
			`, card.cardId, LocationField, card.newPlayerId, card.fieldId)
			if err != nil {
				return fmt.Errorf("plant accepted trade card: %w", err)
			}
			affected, err := result.RowsAffected()
			if err != nil {
				return fmt.Errorf("plant accepted trade card rows affected: %w", err)
			}
			if affected == 0 {
				return ErrCardNotFound
			}

			if _, err := tx.q.ExecContext(ctx, `
				UPDATE fields
				SET bean_id = $2
				WHERE id = $1
			`, card.fieldId, card.beanId); err != nil {
				return fmt.Errorf("set accepted trade field bean: %w", err)
			}
		}

		for _, card := range give {
			if _, err := tx.q.ExecContext(ctx, `
				UPDATE trade_cards
				SET plant_field_id = $3
				WHERE trade_id = $1 AND card_id = $2 AND direction = 'give'
			`, trade.Id, card.cardId, givePlantFields[card.cardId]); err != nil {
				return fmt.Errorf("set accepted trade give plant field: %w", err)
			}
		}

		if _, err := tx.q.ExecContext(ctx, `
			UPDATE trades
			SET status = 'accepted'
			WHERE id = $1 AND game_id = $2
		`, trade.Id, gameId); err != nil {
			return fmt.Errorf("accept trade: %w", err)
		}

		if _, err := tx.q.ExecContext(ctx, `
			UPDATE games
			SET revision = revision + 1
			WHERE id = $1
		`, gameId); err != nil {
			return fmt.Errorf("bump game revision: %w", err)
		}

		trade.Status = "accepted"
		accepted = &trade
		return nil
	})
	if err != nil {
		return nil, err
	}

	return accepted, nil
}

func (s *Store) CompleteThirdPhase(ctx context.Context, gameId, playerId uint64, drawCount uint16) (uint16, error) {
	var nextSeat uint16

	err := s.WithTx(ctx, func(tx *Store) error {
		var currentSeat uint16
		err := tx.q.QueryRowContext(ctx, `
			SELECT current_seat
			FROM games
			WHERE id = $1
		`, gameId).Scan(&currentSeat)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrGameNotFound
		}
		if err != nil {
			return fmt.Errorf("get game for turn end: %w", err)
		}

		var playerSeat uint16
		err = tx.q.QueryRowContext(ctx, `
			SELECT seat
			FROM games_players
			WHERE game_id = $1 AND player_id = $2
		`, gameId, playerId).Scan(&playerSeat)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotPlayerTurn
		}
		if err != nil {
			return fmt.Errorf("get turn end player seat: %w", err)
		}
		if playerSeat != currentSeat {
			return ErrNotPlayerTurn
		}

		var pending bool
		if err := tx.q.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM trades
				WHERE game_id = $1 AND status = 'pending'
			)
		`, gameId).Scan(&pending); err != nil {
			return fmt.Errorf("check pending trade for turn end: %w", err)
		}
		if pending {
			return ErrTradePending
		}

		var remaining uint16
		if err := tx.q.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM cards
			WHERE game_id = $1 AND player_id = $2 AND location = $3
		`, gameId, playerId, LocationPlantTrade).Scan(&remaining); err != nil {
			return fmt.Errorf("count turn end plant trade cards: %w", err)
		}
		if remaining > 0 {
			return ErrThirdPhaseIncomplete
		}

		var maxSeat uint16
		if err := tx.q.QueryRowContext(ctx, `
			SELECT COALESCE(MAX(seat), 0)
			FROM games_players
			WHERE game_id = $1
		`, gameId).Scan(&maxSeat); err != nil {
			return fmt.Errorf("get max seat for turn end: %w", err)
		}

		nextSeat = currentSeat + 1
		if nextSeat > maxSeat {
			nextSeat = 1
		}

		if err := tx.drawCards(ctx, gameId, playerId, drawCount, LocationHand); err != nil {
			return err
		}

		result, err := tx.q.ExecContext(ctx, `
			UPDATE games
			SET current_seat = $2, current_phase = $3, revision = revision + 1
			WHERE id = $1
		`, gameId, nextSeat, PhasePlantFirst)
		if err != nil {
			return fmt.Errorf("advance turn: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("advance turn rows affected: %w", err)
		}
		if affected == 0 {
			return ErrGameNotFound
		}

		return nil
	})
	if err != nil {
		return 0, err
	}

	return nextSeat, nil
}

func (s *Store) GetFieldHarvestInfo(ctx context.Context, gameId, fieldId, playerId uint64) (*FieldHarvestInfo, error) {
	var (
		info      FieldHarvestInfo
		beanId    sql.NullInt64
		cardCount uint16
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT fields.id, fields.bean_id, COUNT(cards.id)
		FROM fields
		LEFT JOIN cards ON cards.field_id = fields.id AND cards.location = $4
		WHERE fields.id = $1 AND fields.game_id = $2 AND fields.player_id = $3
		GROUP BY fields.id, fields.bean_id
	`, fieldId, gameId, playerId, LocationField).Scan(&info.FieldId, &beanId, &cardCount)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrFieldNotOwned
	}
	if err != nil {
		return nil, fmt.Errorf("get field harvest info: %w", err)
	}
	if !beanId.Valid || cardCount == 0 {
		return nil, ErrFieldEmpty
	}

	info.BeanId = uint16(beanId.Int64)
	info.CardCount = cardCount
	return &info, nil
}

func (s *Store) HarvestField(ctx context.Context, gameId, fieldId, playerId uint64, redeemedCount, coins uint16) (uint32, error) {
	var totalCoins uint32

	err := s.WithTx(ctx, func(tx *Store) error {
		rows, err := tx.q.QueryContext(ctx, `
			SELECT id
			FROM cards
			WHERE game_id = $1
				AND field_id = $2
				AND player_id = $3
				AND location = $4
			ORDER BY id
		`, gameId, fieldId, playerId, LocationField)
		if err != nil {
			return fmt.Errorf("list field cards to harvest: %w", err)
		}

		var cardIds []uint64
		for rows.Next() {
			var cardId uint64
			if err := rows.Scan(&cardId); err != nil {
				rows.Close()
				return fmt.Errorf("scan field card to harvest: %w", err)
			}
			cardIds = append(cardIds, cardId)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("iterate field cards to harvest: %w", err)
		}
		rows.Close()

		if len(cardIds) == 0 {
			return ErrFieldEmpty
		}
		if int(redeemedCount) > len(cardIds) {
			return ErrInvalidHarvest
		}

		for i, cardId := range cardIds {
			if i < int(redeemedCount) {
				if _, err := tx.q.ExecContext(ctx, `
					UPDATE cards
					SET location = $2, field_id = NULL, position = NULL
					WHERE id = $1
				`, cardId, LocationRedeemed); err != nil {
					return fmt.Errorf("redeem harvested card: %w", err)
				}
				continue
			}

			if _, err := tx.q.ExecContext(ctx, `
				UPDATE cards
				SET location = $2, field_id = NULL, position = NULL, player_id = NULL
				WHERE id = $1
			`, cardId, LocationDiscard); err != nil {
				return fmt.Errorf("discard harvested card: %w", err)
			}
		}

		result, err := tx.q.ExecContext(ctx, `
			UPDATE fields
			SET bean_id = NULL
			WHERE id = $1 AND game_id = $2 AND player_id = $3
		`, fieldId, gameId, playerId)
		if err != nil {
			return fmt.Errorf("clear harvested field: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("clear harvested field rows affected: %w", err)
		}
		if affected == 0 {
			return ErrFieldNotOwned
		}

		err = tx.q.QueryRowContext(ctx, `
			UPDATE games_players
			SET coins = coins + $3
			WHERE game_id = $1 AND player_id = $2
			RETURNING coins
		`, gameId, playerId, coins).Scan(&totalCoins)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPlayerNotFound
		}
		if err != nil {
			return fmt.Errorf("award harvest coins: %w", err)
		}

		if _, err := tx.q.ExecContext(ctx, `
			UPDATE games
			SET revision = revision + 1
			WHERE id = $1
		`, gameId); err != nil {
			return fmt.Errorf("bump game revision: %w", err)
		}

		return nil
	})
	if err != nil {
		return 0, err
	}

	return totalCoins, nil
}

func (s *Store) SetGamePhase(ctx context.Context, gameId uint64, phase Phase) error {
	result, err := s.q.ExecContext(ctx, `
		UPDATE games
		SET current_phase = $2, revision = revision + 1
		WHERE id = $1
	`, gameId, phase)
	if err != nil {
		return fmt.Errorf("set game phase: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("set game phase rows affected: %w", err)
	}
	if affected == 0 {
		return ErrGameNotFound
	}

	return nil
}

func (s *Store) GetNumberOfPlayerCards(ctx context.Context, gameId uint64, playerId uint64) (uint16, error) {
	var numPlayerCards uint16

	err := s.db.QueryRowContext(ctx, `
		SELECT
			count(*)
		FROM cards
		WHERE game_id = $1 AND player_id = $2 AND location = $3
	`, gameId, playerId, LocationHand).Scan(&numPlayerCards)

	if err != nil {
		return numPlayerCards, err
	}

	return numPlayerCards, nil
}

func (s *Store) CreateGame(ctx context.Context) (*Game, *Player, error) {
	var (
		game   *Game
		player *Player
	)

	err := s.WithTx(ctx, func(tx *Store) error {
		var err error

		if game, err = tx.insertGame(ctx); err != nil {
			return err
		}

		playerId, err := tx.insertPlayer(ctx)
		if err != nil {
			return err
		}

		const hostSeat = 1
		if err := tx.insertGamePlayer(ctx, game.Id, playerId, hostSeat); err != nil {
			return err
		}

		player = &Player{Id: playerId, Seat: hostSeat}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return game, player, nil
}

func (s *Store) JoinGame(ctx context.Context, gameId uint64) (*Player, error) {
	var player *Player

	err := s.WithTx(ctx, func(tx *Store) error {
		state, err := tx.lockGameState(ctx, gameId)
		if err != nil {
			return err
		}
		if state != StateLobby {
			return ErrGameStarted
		}

		seat, err := tx.nextSeat(ctx, gameId)
		if err != nil {
			return err
		}

		playerId, err := tx.insertPlayer(ctx)
		if err != nil {
			return err
		}

		if err := tx.insertGamePlayer(ctx, gameId, playerId, seat); err != nil {
			return err
		}

		player = &Player{Id: playerId, Seat: seat}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return player, nil
}

func (s *Store) CountPlayers(ctx context.Context, gameId uint64) (uint16, error) {
	var count uint16
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM games_players
		WHERE game_id = $1
	`, gameId).Scan(&count); err != nil {
		return 0, fmt.Errorf("count game players: %w", err)
	}

	return count, nil
}

func (s *Store) ListPlayers(ctx context.Context, gameId uint64) ([]Player, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT player_id, seat
		FROM games_players
		WHERE game_id = $1
		ORDER BY seat
	`, gameId)
	if err != nil {
		return nil, fmt.Errorf("list game players: %w", err)
	}
	defer rows.Close()

	var players []Player
	for rows.Next() {
		var player Player
		if err := rows.Scan(&player.Id, &player.Seat); err != nil {
			return nil, fmt.Errorf("scan game player: %w", err)
		}
		players = append(players, player)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate game players: %w", err)
	}

	return players, nil
}

func (s *Store) GetPublicState(ctx context.Context, gameId uint64) (*PublicGameState, error) {
	var (
		state     PublicGameState
		variantId sql.NullInt64
	)

	err := s.q.QueryRowContext(ctx, `
		SELECT id, shuffle_number, current_seat, current_phase, variant_id, state, revision
		FROM games
		WHERE id = $1
	`, gameId).Scan(
		&state.Game.Id,
		&state.Game.ShuffleNumber,
		&state.Game.CurrentSeat,
		&state.Game.CurrentPhase,
		&variantId,
		&state.Game.State,
		&state.Revision,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrGameNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get public game state: %w", err)
	}
	if variantId.Valid {
		v := uint16(variantId.Int64)
		state.Game.VariantId = &v
	}

	if err := s.q.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM cards
		WHERE game_id = $1 AND location = $2
	`, gameId, LocationDraw).Scan(&state.DeckCount); err != nil {
		return nil, fmt.Errorf("count draw pile: %w", err)
	}

	rows, err := s.q.QueryContext(ctx, `
		SELECT player_id, seat, coins
		FROM games_players
		WHERE game_id = $1
		ORDER BY seat, player_id
	`, gameId)
	if err != nil {
		return nil, fmt.Errorf("list public state players: %w", err)
	}

	state.Players = make([]PublicPlayer, 0)
	playerIndex := make(map[uint64]int)
	for rows.Next() {
		var player PublicPlayer
		if err := rows.Scan(&player.Id, &player.Seat, &player.Coins); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan public state player: %w", err)
		}
		player.Fields = make([]PublicField, 0)
		player.PlantTrade = make([]StateCard, 0)
		playerIndex[player.Id] = len(state.Players)
		state.Players = append(state.Players, player)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate public state players: %w", err)
	}
	rows.Close()

	type fieldRef struct {
		playerIndex int
		fieldIndex  int
	}
	fieldRefs := make(map[uint64]fieldRef)

	rows, err = s.q.QueryContext(ctx, `
		SELECT fields.id, fields.player_id, fields.bean_id, beans.name
		FROM fields
		LEFT JOIN beans ON beans.id = fields.bean_id
		WHERE fields.game_id = $1
		ORDER BY fields.player_id, fields.id
	`, gameId)
	if err != nil {
		return nil, fmt.Errorf("list public state fields: %w", err)
	}

	for rows.Next() {
		var (
			fieldId  uint64
			playerId uint64
			beanId   sql.NullInt64
			beanName sql.NullString
		)
		if err := rows.Scan(&fieldId, &playerId, &beanId, &beanName); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan public state field: %w", err)
		}

		pi, ok := playerIndex[playerId]
		if !ok {
			continue
		}

		field := PublicField{
			Id:    fieldId,
			Cards: make([]StateCard, 0),
		}
		if beanId.Valid {
			b := uint16(beanId.Int64)
			field.BeanId = &b
		}
		if beanName.Valid {
			name := beanName.String
			field.BeanName = &name
		}

		fieldRefs[fieldId] = fieldRef{playerIndex: pi, fieldIndex: len(state.Players[pi].Fields)}
		state.Players[pi].Fields = append(state.Players[pi].Fields, field)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate public state fields: %w", err)
	}
	rows.Close()

	rows, err = s.q.QueryContext(ctx, `
		SELECT cards.id, cards.bean_id, beans.name, cards.field_id
		FROM cards
		JOIN beans ON beans.id = cards.bean_id
		WHERE cards.game_id = $1
			AND cards.location = $2
			AND cards.field_id IS NOT NULL
		ORDER BY cards.field_id, cards.id
	`, gameId, LocationField)
	if err != nil {
		return nil, fmt.Errorf("list public state field cards: %w", err)
	}

	for rows.Next() {
		var (
			card    StateCard
			fieldId uint64
		)
		if err := rows.Scan(&card.Id, &card.BeanId, &card.BeanName, &fieldId); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan public state field card: %w", err)
		}

		ref, ok := fieldRefs[fieldId]
		if !ok {
			continue
		}
		state.Players[ref.playerIndex].Fields[ref.fieldIndex].Cards = append(
			state.Players[ref.playerIndex].Fields[ref.fieldIndex].Cards,
			card,
		)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate public state field cards: %w", err)
	}
	rows.Close()

	rows, err = s.q.QueryContext(ctx, `
		SELECT cards.id, cards.bean_id, beans.name, cards.player_id
		FROM cards
		JOIN beans ON beans.id = cards.bean_id
		WHERE cards.game_id = $1
			AND cards.location = $2
			AND cards.player_id IS NOT NULL
		ORDER BY cards.player_id, cards.position NULLS LAST, cards.id
	`, gameId, LocationPlantTrade)
	if err != nil {
		return nil, fmt.Errorf("list public state plant trade cards: %w", err)
	}

	for rows.Next() {
		var (
			card     StateCard
			playerId uint64
		)
		if err := rows.Scan(&card.Id, &card.BeanId, &card.BeanName, &playerId); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan public state plant trade card: %w", err)
		}

		pi, ok := playerIndex[playerId]
		if !ok {
			continue
		}
		state.Players[pi].PlantTrade = append(state.Players[pi].PlantTrade, card)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate public state plant trade cards: %w", err)
	}
	rows.Close()

	return &state, nil
}

func (s *Store) GetGameState(ctx context.Context, gameId, playerId uint64) (*GameStateResponse, error) {
	public, err := s.GetPublicState(ctx, gameId)
	if err != nil {
		return nil, err
	}

	var me *PublicPlayer
	for i := range public.Players {
		if public.Players[i].Id == playerId {
			me = &public.Players[i]
			break
		}
	}
	if me == nil {
		return nil, ErrPlayerNotFound
	}

	hand, err := s.getHand(ctx, gameId, playerId)
	if err != nil {
		return nil, err
	}

	return &GameStateResponse{
		Revision:  public.Revision,
		Game:      public.Game,
		Players:   public.Players,
		DeckCount: public.DeckCount,
		Me: MeState{
			Id:    me.Id,
			Seat:  me.Seat,
			Coins: me.Coins,
			Hand:  hand,
		},
	}, nil
}

func (s *Store) GetHand(ctx context.Context, gameId, playerId uint64) (*HandResponse, error) {
	var revision uint64
	err := s.q.QueryRowContext(ctx, `
		SELECT games.revision
		FROM games
		JOIN games_players ON games_players.game_id = games.id
		WHERE games.id = $1 AND games_players.player_id = $2
	`, gameId, playerId).Scan(&revision)
	if errors.Is(err, sql.ErrNoRows) {
		var exists bool
		if existsErr := s.q.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM games WHERE id = $1)
		`, gameId).Scan(&exists); existsErr != nil {
			return nil, fmt.Errorf("check game exists: %w", existsErr)
		}
		if !exists {
			return nil, ErrGameNotFound
		}
		return nil, ErrPlayerNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get hand revision: %w", err)
	}

	hand, err := s.getHand(ctx, gameId, playerId)
	if err != nil {
		return nil, err
	}

	return &HandResponse{Revision: revision, Hand: hand}, nil
}

func (s *Store) getHand(ctx context.Context, gameId, playerId uint64) ([]StateCard, error) {
	rows, err := s.q.QueryContext(ctx, `
		SELECT cards.id, cards.bean_id, beans.name
		FROM cards
		JOIN beans ON beans.id = cards.bean_id
		WHERE cards.game_id = $1
			AND cards.player_id = $2
			AND cards.location = $3
		ORDER BY cards.position NULLS LAST, cards.id
	`, gameId, playerId, LocationHand)
	if err != nil {
		return nil, fmt.Errorf("list hand cards: %w", err)
	}
	defer rows.Close()

	hand := make([]StateCard, 0)
	for rows.Next() {
		var card StateCard
		if err := rows.Scan(&card.Id, &card.BeanId, &card.BeanName); err != nil {
			return nil, fmt.Errorf("scan hand card: %w", err)
		}
		hand = append(hand, card)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate hand cards: %w", err)
	}

	return hand, nil
}

func (s *Store) StartGame(ctx context.Context, gameId uint64, variantId uint16, playerCards map[uint64][]uint16, remainingDeck []uint16) (*Game, error) {
	var game Game
	err := s.WithTx(ctx, func(tx *Store) error {
		if err := tx.insertCardsAtGameStart(ctx, gameId, playerCards, remainingDeck); err != nil {
			return err
		}

		for playerId := range playerCards {
			for _ = range 2 {
				tx.allocateFieldToPlayer(ctx, gameId, playerId)
			}
		}

		if err := tx.q.QueryRowContext(ctx, `
			UPDATE games
			SET variant_id = $2, state = 'started', revision = revision + 1
			WHERE id = $1
			RETURNING id, shuffle_number, current_seat, current_phase, variant_id, state
		`, gameId, variantId).Scan(
			&game.Id,
			&game.ShuffleNumber,
			&game.CurrentSeat,
			&game.CurrentPhase,
			&game.VariantId,
			&game.State,
		); err != nil {
			return fmt.Errorf("start game: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &game, nil
}

func (s *Store) BeginGameStart(ctx context.Context, gameId uint64) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE games
		SET state = 'starting'
		WHERE id = $1 AND state = 'lobby'
	`, gameId)
	if err != nil {
		return fmt.Errorf("begin game start: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("begin game start rows affected: %w", err)
	}
	if affected > 0 {
		return nil
	}

	state, err := s.GameState(ctx, gameId)
	if err != nil {
		return err
	}
	if state == StateStarted {
		return ErrGameStarted
	}

	return ErrGameStarting
}

func (s *Store) AbortGameStart(ctx context.Context, gameId uint64) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE games
		SET state = 'lobby'
		WHERE id = $1 AND state = 'starting'
	`, gameId)
	if err != nil {
		return fmt.Errorf("abort game start: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("abort game start rows affected: %w", err)
	}
	if affected > 0 {
		return nil
	}

	state, err := s.GameState(ctx, gameId)
	if err != nil {
		return err
	}
	if state == StateStarted {
		return ErrGameStarted
	}

	return nil
}

func (s *Store) GameState(ctx context.Context, gameId uint64) (State, error) {
	var state State
	if err := s.db.QueryRowContext(ctx, `
		SELECT state
		FROM games
		WHERE id = $1
	`, gameId).Scan(&state); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrGameNotFound
		}
		return "", fmt.Errorf("find game state: %w", err)
	}

	return state, nil
}

func (s *Store) GetGamePhase(ctx context.Context, gameId uint64) (Phase, error) {
	var phase Phase
	if err := s.q.QueryRowContext(ctx, `
		SELECT current_phase
		FROM games
		WHERE id = $1
	`, gameId).Scan(&phase); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrGameNotFound
		}
		return 0, fmt.Errorf("get game phase: %w", err)
	}

	return phase, nil
}

func (s *Store) insertCardsAtGameStart(ctx context.Context, gameId uint64, playerCards map[uint64][]uint16, remainingDeck []uint16) error {
	for playerId, cards := range playerCards {
		for position, beanId := range cards {
			if err := s.insertPlayerCard(ctx, gameId, playerId, beanId, position); err != nil {
				return fmt.Errorf("insert cards: %w", err)
			}
		}
	}

	for position, beanId := range remainingDeck {
		if err := s.insertRemainingDeck(ctx, gameId, beanId, position); err != nil {
			return fmt.Errorf("insert cards: %w", err)
		}
	}

	return nil
}

func (s *Store) insertPlayerCard(ctx context.Context, gameId, playerId uint64, beanId uint16, position int) error {
	if _, err := s.q.ExecContext(ctx, `
		INSERT INTO cards (
			game_id,
			bean_id,
			location,
			position,
			player_id
		)
		VALUES ($1, $2, $3, $4, $5)
	`, gameId, beanId, LocationHand, position, playerId); err != nil {
		return fmt.Errorf("insert player card: %w", err)
	}

	return nil
}

func (s *Store) insertRemainingDeck(ctx context.Context, gameId uint64, beanId uint16, position int) error {
	if _, err := s.q.ExecContext(ctx, `
		INSERT INTO cards (
			game_id,
			bean_id,
			location,
			position
		)
		VALUES ($1, $2, $3, $4)
	`, gameId, beanId, LocationDraw, position); err != nil {
		return fmt.Errorf("insert remaining deck: %w", err)
	}

	return nil

}

func (s *Store) allocateFieldToPlayer(ctx context.Context, gameId uint64, playerId uint64) error {
	if _, err := s.q.ExecContext(ctx, `
		INSERT INTO fields (game_id, player_id)
		VALUES ($1, $2)
	`, gameId, playerId); err != nil {
		return err
	}

	return nil
}

func (s *Store) insertGame(ctx context.Context) (*Game, error) {
	var game Game
	if err := s.q.QueryRowContext(ctx, `
		INSERT INTO games DEFAULT VALUES
		RETURNING id, shuffle_number, current_seat, current_phase, variant_id, state
	`).Scan(
		&game.Id,
		&game.ShuffleNumber,
		&game.CurrentSeat,
		&game.CurrentPhase,
		&game.VariantId,
		&game.State,
	); err != nil {
		return nil, fmt.Errorf("insert game: %w", err)
	}
	return &game, nil
}

func (s *Store) insertGamePlayer(ctx context.Context, gameId, playerId uint64, seat uint16) error {
	if _, err := s.q.ExecContext(ctx, `
		INSERT INTO games_players (game_id, player_id, seat)
		VALUES ($1, $2, $3)
	`, gameId, playerId, seat); err != nil {
		return fmt.Errorf("insert game player: %w", err)
	}
	return nil
}

func (s *Store) insertPlayer(ctx context.Context) (uint64, error) {
	var id uint64
	err := s.q.QueryRowContext(ctx, `
		INSERT INTO players DEFAULT VALUES
		RETURNING id
	`).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert player: %w", err)
	}

	return id, nil
}

func (s *Store) lockGameState(ctx context.Context, gameId uint64) (State, error) {
	var state State
	if err := s.q.QueryRowContext(ctx, `
		SELECT state
		FROM games
		WHERE id = $1
		FOR UPDATE
	`, gameId).Scan(&state); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrGameNotFound
		}
		return "", fmt.Errorf("lock game: %w", err)
	}
	return state, nil
}

func (s *Store) nextSeat(ctx context.Context, gameId uint64) (uint16, error) {
	var seat uint16
	if err := s.q.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(seat), 0) + 1
		FROM games_players
		WHERE game_id = $1
	`, gameId).Scan(&seat); err != nil {
		return 0, fmt.Errorf("next seat: %w", err)
	}
	return seat, nil
}
