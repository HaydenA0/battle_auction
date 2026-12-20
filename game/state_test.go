package game

import (
	"math/rand/v2"
	"strings"
	"testing"
)

func bid(n int) Action { return Action{Action: ActionBid, Amount: &n} }

var stop = Action{Action: ActionStop}

func mustApply(t *testing.T, g *Game, p PlayerID, a Action) Outcome {
	t.Helper()
	out, err := g.Apply(p, a)
	if err != nil {
		t.Fatalf("%s %+v: %v", p, a, err)
	}
	return out
}

func TestNewItemScoresInRange(t *testing.T) {
	g := New(rand.New(rand.NewPCG(1, 2)))
	if len(g.items) != NumItems {
		t.Fatalf("got %d items, want %d", len(g.items), NumItems)
	}
	for _, it := range g.items {
		if it.Score < MinItemScore || it.Score > MaxItemScore {
			t.Errorf("item score %d out of range", it.Score)
		}
	}
	if g.Status != StatusWaiting {
		t.Errorf("status %q before Start, want waiting", g.Status)
	}
}

func TestBiddingRound(t *testing.T) {
	g := NewWithItems([]Item{{75}, {40}})
	g.Start()

	if g.Round != 1 || g.ActivePlayer != Player1 || g.CurrentItem.Score != 75 {
		t.Fatalf("bad first round: %+v", g.State)
	}
	mustApply(t, g, Player1, bid(10))
	mustApply(t, g, Player2, bid(12))
	out := mustApply(t, g, Player1, stop)

	if out.Winner != Player2 || out.Price != 12 || out.Item.Score != 75 {
		t.Fatalf("outcome %+v", out)
	}
	p2 := g.Players[Player2]
	if p2.Money != 88 || p2.Score != 75 || len(p2.ItemsWon) != 1 {
		t.Errorf("player2 %+v", p2)
	}
	if g.Players[Player1].Money != 100 {
		t.Errorf("loser paid: %+v", g.Players[Player1])
	}

	// Round 2 is opened by player2, at price 0.
	if g.Round != 2 || g.ActivePlayer != Player2 || g.CurrentPrice != 0 || g.CurrentItem.Score != 40 {
		t.Fatalf("bad second round: %+v", g.State)
	}
}

func TestOpenerStopsGivesItemForFree(t *testing.T) {
	g := NewWithItems([]Item{{50}})
	g.Start()
	out := mustApply(t, g, Player1, stop)
	if out.Winner != Player2 || out.Price != 0 {
		t.Fatalf("outcome %+v", out)
	}
	if g.Players[Player2].Money != 100 || g.Players[Player2].Score != 50 {
		t.Errorf("player2 %+v", g.Players[Player2])
	}
}

func TestGameFinishes(t *testing.T) {
	g := NewWithItems([]Item{{10}, {20}, {30}})
	g.Start()
	mustApply(t, g, Player1, stop) // p2 gets 10
	mustApply(t, g, Player2, stop) // p1 gets 20
	mustApply(t, g, Player1, stop) // p2 gets 30

	if g.Status != StatusFinished {
		t.Fatalf("status %q, want finished", g.Status)
	}
	if g.Winner() != Player2 {
		t.Errorf("winner %q, want player2", g.Winner())
	}
	if _, err := g.Apply(Player1, stop); err == nil {
		t.Error("move accepted after the game finished")
	}
}

func TestDraw(t *testing.T) {
	g := NewWithItems([]Item{{10}, {10}})
	g.Start()
	mustApply(t, g, Player1, stop)
	mustApply(t, g, Player2, stop)
	if g.Winner() != "" {
		t.Errorf("winner %q, want draw", g.Winner())
	}
}

func TestInvalidMoves(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(g *Game)
		player  PlayerID
		action  Action
		wantErr string
	}{
		{"wrong turn", nil, Player2, bid(5), "turn"},
		{"zero bid", nil, Player1, bid(0), "strictly higher"},
		{"negative bid", nil, Player1, bid(-3), "strictly higher"},
		{"equal bid", func(g *Game) { g.Apply(Player1, bid(5)) }, Player2, bid(5), "strictly higher"},
		{"over budget", nil, Player1, bid(101), "more than your money"},
		{"bid without amount", nil, Player1, Action{Action: ActionBid}, "amount"},
		{"unknown action", nil, Player1, Action{Action: "pass"}, "unknown action"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithItems([]Item{{50}})
			g.Start()
			if tt.setup != nil {
				tt.setup(g)
			}
			before := g.Snapshot()
			_, err := g.Apply(tt.player, tt.action)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
			}
			if g.CurrentPrice != before.CurrentPrice || g.ActivePlayer != before.ActivePlayer {
				t.Error("invalid move changed the state")
			}
		})
	}
}

func TestBidLimitedByRemainingMoney(t *testing.T) {
	g := NewWithItems([]Item{{50}, {50}})
	g.Start()
	mustApply(t, g, Player1, bid(90))
	mustApply(t, g, Player2, stop) // p1 pays 90, has 10 left
	mustApply(t, g, Player2, bid(5))
	if _, err := g.Apply(Player1, bid(11)); err == nil {
		t.Error("bid above remaining money accepted")
	}
	mustApply(t, g, Player1, bid(10))
}

func TestSnapshotIsIndependent(t *testing.T) {
	g := NewWithItems([]Item{{50}})
	g.Start()
	s := g.Snapshot()
	s.Players[Player1].Money = 0
	s.Players[Player1].ItemsWon = append(s.Players[Player1].ItemsWon, Item{1})
	if g.Players[Player1].Money != 100 || len(g.Players[Player1].ItemsWon) != 0 {
		t.Error("snapshot shares memory with the game")
	}
}

func TestParseAction(t *testing.T) {
	ok := []string{
		`{"action":"bid","amount":15}`,
		`{"action":"stop"}`,
		`  {"action": "stop"}  `,
	}
	for _, in := range ok {
		if _, err := ParseAction([]byte(in)); err != nil {
			t.Errorf("%s: %v", in, err)
		}
	}

	bad := map[string]string{
		``:                                   "empty",
		`hello`:                              "invalid JSON",
		`{"action":"bid"}`:                   "amount",
		`{"action":"bid","amount":"15"}`:     `"amount" must be an integer`,
		`{"action":"bid","amount":1.5}`:      `"amount"`,
		`{"action":"stop","amount":3}`:       "takes no",
		`{"amount":3}`:                       "missing",
		`{"action":"fold"}`:                  "unknown action",
		`{"action":"stop","extra":1}`:        "unknown field",
		`{"action":"stop"}{"action":"stop"}`: "extra data",
	}
	for in, want := range bad {
		_, err := ParseAction([]byte(in))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want containing %q", in, err, want)
		}
	}
}
