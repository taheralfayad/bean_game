ALTER TABLE games
ADD COLUMN revision BIGINT NOT NULL DEFAULT 0 CHECK (revision >= 0);

CREATE INDEX cards_game_location_player_idx ON cards (game_id, location, player_id);
CREATE INDEX cards_game_field_idx ON cards (game_id, field_id);
CREATE INDEX fields_game_player_idx ON fields (game_id, player_id);
CREATE INDEX games_players_game_seat_idx ON games_players (game_id, seat);
