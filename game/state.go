// Package game holds the auction game state and enforces the rules.
package game

import (
	"fmt"
	"math/rand/v2"
)

const (
	NumItems      = 10
	MinItemScore  = 10
	MaxItemScore  = 100
	StartingMoney = 100
)

type Status string

const (
	StatusWaiting  Status = "waiting"
	StatusBidding  Status = "bidding"
	StatusFinished Status = "finished"
)

type PlayerID string

const (
	Player1 PlayerID = "player1"
	Player2 PlayerID = "player2"
)

// Other returns the opponent of p.
func (p PlayerID) Other() PlayerID {
	if p == Player1 {
		return Player2
	}
	return Player1
}

type Item struct {
	Score int `json:"score"`
}

type Player struct {
	Money    int    `json:"money"`
	Score    int    `json:"score"`
	ItemsWon []Item `json:"itemsWon"`
}

// State is what the players see, as described in the README.
type State struct {
	Round        int                  `json:"round"`
	CurrentItem  Item                 `json:"currentItem"`
	CurrentPrice int                  `json:"currentPrice"`
	ActivePlayer PlayerID             `json:"activePlayer"`
	Players      map[PlayerID]*Player `json:"players"`
	Status       Status               `json:"status"`
}

// Game is the full game: the public State plus what the players don't see.
type Game struct {
	State
	items []Item
}

// New creates a game with NumItems items of random score. Call Start to
// begin the first round.
func New(rng *rand.Rand) *Game {
	items := make([]Item, NumItems)
	for i := range items {
		items[i] = Item{Score: MinItemScore + rng.IntN(MaxItemScore-MinItemScore+1)}
	}
	return NewWithItems(items)
}

// NewWithItems creates a game over the given items, in order.
func NewWithItems(items []Item) *Game {
	return &Game{
		State: State{
			Players: map[PlayerID]*Player{
				Player1: {Money: StartingMoney, ItemsWon: []Item{}},
				Player2: {Money: StartingMoney, ItemsWon: []Item{}},
			},
			Status: StatusWaiting,
		},
		items: items,
	}
}

// Start begins the first round.
func (g *Game) Start() {
	if g.Status != StatusWaiting {
		return
	}
	g.startRound(1)
}

// startRound puts item n up for auction. Players take turns opening:
// player1 opens odd rounds, player2 even ones.
func (g *Game) startRound(n int) {
	if n > len(g.items) {
		g.Status = StatusFinished
		g.CurrentItem = Item{}
		g.CurrentPrice = 0
		g.ActivePlayer = ""
		return
	}
	g.Round = n
	g.CurrentItem = g.items[n-1]
	g.CurrentPrice = 0
	g.ActivePlayer = Player1
	if n%2 == 0 {
		g.ActivePlayer = Player2
	}
	g.Status = StatusBidding
}

// Outcome describes what an applied action did.
type Outcome struct {
	// Winner is set when the action ended the round.
	Winner PlayerID
	Price  int
	Item   Item
}

// Apply plays action a for player p. It returns an error, and leaves the
// game unchanged, if the action breaks the rules.
func (g *Game) Apply(p PlayerID, a Action) (Outcome, error) {
	if g.Status != StatusBidding {
		return Outcome{}, fmt.Errorf("game is not in bidding state (status %q)", g.Status)
	}
	if p != g.ActivePlayer {
		return Outcome{}, fmt.Errorf("it is %s's turn, not %s's", g.ActivePlayer, p)
	}

	switch a.Action {
	case ActionBid:
		money := g.Players[p].Money
		switch {
		case a.Amount == nil:
			return Outcome{}, fmt.Errorf(`"bid" needs an "amount"`)
		case *a.Amount <= g.CurrentPrice:
			return Outcome{}, fmt.Errorf("bid of %d must be strictly higher than the current price %d", *a.Amount, g.CurrentPrice)
		case *a.Amount > money:
			return Outcome{}, fmt.Errorf("bid of %d is more than your money (%d)", *a.Amount, money)
		}
		g.CurrentPrice = *a.Amount
		g.ActivePlayer = p.Other()
		return Outcome{}, nil

	case ActionStop:
		// The other player takes the item at the current price. If nobody
		// has bid yet, that's the opener stopping and the item goes for 0.
		winner := p.Other()
		out := Outcome{Winner: winner, Price: g.CurrentPrice, Item: g.CurrentItem}
		w := g.Players[winner]
		w.Money -= g.CurrentPrice
		w.Score += g.CurrentItem.Score
		w.ItemsWon = append(w.ItemsWon, g.CurrentItem)
		g.startRound(g.Round + 1)
		return out, nil

	default:
		return Outcome{}, fmt.Errorf("unknown action %q", a.Action)
	}
}

// Winner returns the player with the higher score once the game is
// finished, or "" for a draw or an unfinished game.
func (g *Game) Winner() PlayerID {
	if g.Status != StatusFinished {
		return ""
	}
	s1, s2 := g.Players[Player1].Score, g.Players[Player2].Score
	switch {
	case s1 > s2:
		return Player1
	case s2 > s1:
		return Player2
	}
	return ""
}

// Snapshot returns a deep copy of the public state, safe to hand out.
func (g *Game) Snapshot() State {
	s := g.State
	s.Players = make(map[PlayerID]*Player, len(g.Players))
	for id, p := range g.Players {
		cp := *p
		cp.ItemsWon = append([]Item{}, p.ItemsWon...)
		s.Players[id] = &cp
	}
	return s
}
