DROP INDEX games_players_game_seat_idx;
DROP INDEX fields_game_player_idx;
DROP INDEX cards_game_field_idx;
DROP INDEX cards_game_location_player_idx;

ALTER TABLE games DROP COLUMN revision;
