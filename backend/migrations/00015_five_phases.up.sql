ALTER TABLE games DROP CONSTRAINT games_current_phase_check;

UPDATE games SET current_phase = current_phase + 1 WHERE current_phase >= 2;

ALTER TABLE games
ADD CONSTRAINT games_current_phase_check CHECK (current_phase BETWEEN 1 AND 5);
