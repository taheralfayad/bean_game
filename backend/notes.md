- card dealing
  - 3-5 player variant:
    - all players get 5 cards

  - 6-7 player variant:
    - player left of dealer gets 3 cards, second player gets 4, third player gets 5, everyone else gets 6

- cards not present in each variant:
  - 3 player variant:
    - keep all cards
  - 4-5 player variant:
    - remove coffee beans
  - 6-7 player variant:
    - remove cocoa beans and garden beans

- drawing mechanism:
  - 3-5 player variant:
    - each player draws 3 cards
  - 6-7 player variant:
    - each player draws 4

- at any given point in the game:
  - player can discard from their fields and get coins

- first phase mechanism:
  - player automatically plays the first card in their hand
    - if at least one field is empty, place it there

    - if no fields are empty:
      - if a field already contains the bean that the player has, allow the player to place it there

      - if not:
        - if both fields have more than one card or if both fields only have one card, let the player choose which field to discard
        - if one field has one card, the other has multiple, automatically discard the one that has multiple, and calculate the coins that the player has reaped (if any)

  - player can choose to place the second card in their hand

- second phase mechanism:
  - player draws two cards from the deck, chooses to plant either of the two cards (same discard rules as above apply)

- third phase mechanism:
  - player can trade/volunteer cards from their hand

- fourth phase mechanism:
  - once the two cards drawn from the deck are dealt with, player draws as many cards as defined in their `game_variant`, then their turn ends.

- game endpoints needing to retrieve game_id/user_id from JWT:
  - StartGame: needs to get the ID of the game that's starting, potentially the user's id to verify that they're admin.

  - FirstPhase: needs to get ID of the game the plant is happening in, as well as the ID of the user planting

  - FirstPhaseOptional: same deal as above
