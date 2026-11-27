ALTER TABLE fields DROP COLUMN game_id;

ALTER TABLE fields DROP COLUMN player_id;

ALTER TABLE fields
ADD COLUMN game_player_id BIGINT REFERENCES games_players(id) ON DELETE CASCADE;
