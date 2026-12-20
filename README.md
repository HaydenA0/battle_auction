# SCRM

### Rules:

* There are 2 players.
* There are 10 items, each with a randomly chosen score from 10 to 100.
* Each player starts with $100.

**How to Play:**
* Each round, the players are presented with one item and shown its score.
* The item starts at $0. One player sets a price, and the other player either offers a strictly higher amount or stops.
* When a player stops, the other player takes the item.

**Goal:**

* Maximize the total score of the items held at the end of the game.



------


### Interface :

The game should take 2 paths, each path is a binary 
the binary will play the game
The game send them :
{
  "round": 1,
  "currentItem": { "score": 75 },
  "currentPrice": 12,
  "activePlayer": "player2",
  "players": {
    "player1": { "money": 100, "score": 0, "itemsWon": [] },
    "player2": { "money": 100, "score": 0, "itemsWon": [] }
  },
  "status": "bidding" // "waiting", "bidding", "finished"
}

The binaries (players) respond with something like this :

{
  "action": "bid",
  "amount": 15
}

or this 

{
  "action": "stop"
}

otherwise the game stops and tell them where the issue in their response is


