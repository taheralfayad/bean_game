ALTER TABLE trade_cards DROP CONSTRAINT trade_cards_check;

ALTER TABLE trade_cards
ADD CONSTRAINT trade_cards_receive_plant_field_required
CHECK (direction <> 'receive' OR plant_field_id IS NOT NULL);
