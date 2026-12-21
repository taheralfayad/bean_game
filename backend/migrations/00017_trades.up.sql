CREATE TABLE trades (
	id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	game_id BIGINT NOT NULL REFERENCES games(id) ON DELETE CASCADE,
	proposer_player_id BIGINT NOT NULL REFERENCES players(id),
	recipient_player_id BIGINT NOT NULL REFERENCES players(id),
	status VARCHAR(16) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'rejected', 'cancelled')),
	CHECK (proposer_player_id <> recipient_player_id)
);

CREATE UNIQUE INDEX trades_one_pending_per_game ON trades (game_id) WHERE status = 'pending';

CREATE TABLE trade_cards (
	trade_id BIGINT NOT NULL REFERENCES trades(id) ON DELETE CASCADE,
	card_id BIGINT NOT NULL REFERENCES cards(id),
	direction VARCHAR(8) NOT NULL CHECK (direction IN ('give', 'receive')),
	plant_field_id BIGINT REFERENCES fields(id),
	PRIMARY KEY (trade_id, card_id),
	CHECK (
		(direction = 'give' AND plant_field_id IS NULL)
		OR (direction = 'receive' AND plant_field_id IS NOT NULL)
	)
);

CREATE INDEX trade_cards_card_id_idx ON trade_cards (card_id);
