ALTER TABLE trade_cards DROP CONSTRAINT trade_cards_receive_plant_field_required;

ALTER TABLE trade_cards
ADD CONSTRAINT trade_cards_check
CHECK (
	(direction = 'give' AND plant_field_id IS NULL)
	OR (direction = 'receive' AND plant_field_id IS NOT NULL)
);
