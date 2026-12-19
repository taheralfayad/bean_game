ALTER TABLE cards DROP CONSTRAINT cards_location_check;
UPDATE cards SET location = 'trade' WHERE location = 'plant_trade';
ALTER TABLE cards ALTER COLUMN location TYPE VARCHAR(10);
ALTER TABLE cards ADD CONSTRAINT cards_location_check CHECK (location IN ('draw', 'discard', 'hand', 'field', 'redeemed', 'trade'));
