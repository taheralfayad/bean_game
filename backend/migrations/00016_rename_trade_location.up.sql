ALTER TABLE cards DROP CONSTRAINT cards_location_check;
ALTER TABLE cards ALTER COLUMN location TYPE VARCHAR(16);
UPDATE cards SET location = 'plant_trade' WHERE location = 'trade';
ALTER TABLE cards ADD CONSTRAINT cards_location_check CHECK (location IN ('draw', 'discard', 'hand', 'field', 'redeemed', 'plant_trade'));
