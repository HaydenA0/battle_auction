// Command greedybot is an example player. It values an item at half its
// score and bids one more than the current price until it reaches that.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"github.com/HaydenA0/battle_auction/game"
)

func main() {
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		var s game.State
		if err := json.Unmarshal(in.Bytes(), &s); err != nil {
			fmt.Fprintln(os.Stderr, "greedybot:", err)
			os.Exit(1)
		}
		if s.Status != game.StatusBidding {
			continue
		}
		// We only get the state on our turn, so the active player is us.
		me := s.Players[s.ActivePlayer]
		limit := min(me.Money, s.CurrentItem.Score/2)
		if s.CurrentPrice+1 <= limit {
			fmt.Printf(`{"action":"bid","amount":%d}`+"\n", s.CurrentPrice+1)
		} else {
			fmt.Println(`{"action":"stop"}`)
		}
	}
}
