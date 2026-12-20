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


------


### Running :

Writing an algorithm:

```
./runner myalgo                  # creates myalgo/main.go if it doesn't exist, else plays it against greedybot
./runner myalgo otheralgo        # plays two algorithms against each other
./runner myalgo -b ./somebinary  # plays against any binary
./runner myalgo -seed 42         # extra flags go to the game
```

Running the game directly:

```
go run . [-seed N] [-timeout 5s] <player1-binary> <player2-binary>
go run . ./bot1 ./bot2
```

`examples/greedybot` is a sample player (`go build ./examples/greedybot`).

Protocol details:

* Each binary is started once and talks newline-delimited JSON: one state per line on stdin, one action per line on stdout. stderr is passed through.
* A player only receives the state on its own turn, so `activePlayer` is always itself.
* player1 opens odd rounds, player2 even rounds. The opening bid must be at least 1; if the opener stops instead, the other player takes the item for $0.
* A bid can't be more than the player's remaining money. The winner pays the last bid.
* At the end both players get the final state (`"status": "finished"`), then stdin is closed.
* On an invalid response (bad JSON, illegal bid, timeout, wrong field) the player receives `{"status": "error", "error": "<what was wrong>"}` and the game stops.
