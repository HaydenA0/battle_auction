// Command battle_auction runs a game between two player binaries.
//
// Each player is started once and talks newline-delimited JSON: on its turn
// it receives the game state on stdin and must answer with one action line
// on stdout. When the game ends both players receive the final state, then
// their stdin is closed. Anything a player writes to stderr is passed through.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"time"

	"github.com/HaydenA0/battle_auction/game"
)

type player struct {
	id    game.PlayerID
	path  string
	cmd   *exec.Cmd
	stdin io.WriteCloser
	lines chan []byte
}

func start(id game.PlayerID, path string) (*player, error) {
	cmd := exec.Command(path)
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	p := &player{id: id, path: path, cmd: cmd, stdin: stdin, lines: make(chan []byte)}
	go func() {
		defer close(p.lines)
		r := bufio.NewReader(stdout)
		for {
			line, err := r.ReadBytes('\n')
			if len(line) > 0 {
				p.lines <- line
			}
			if err != nil {
				return
			}
		}
	}()
	return p, nil
}

func (p *player) send(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = p.stdin.Write(append(data, '\n'))
	return err
}

func (p *player) receive(timeout time.Duration) ([]byte, error) {
	select {
	case line, ok := <-p.lines:
		if !ok {
			return nil, errors.New("exited without responding")
		}
		return line, nil
	case <-time.After(timeout):
		return nil, fmt.Errorf("no response within %v", timeout)
	}
}

func (p *player) stop() {
	p.stdin.Close()
	done := make(chan struct{})
	go func() { p.cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		p.cmd.Process.Kill()
		<-done
	}
}

// moveError is a player breaking the protocol or the rules.
type moveError struct {
	player   game.PlayerID
	response string
	err      error
}

func (e *moveError) Error() string {
	if e.response == "" {
		return fmt.Sprintf("%s: %v", e.player, e.err)
	}
	return fmt.Sprintf("%s: %v (response: %s)", e.player, e.err, e.response)
}

func run(g *game.Game, players map[game.PlayerID]*player, timeout time.Duration) error {
	g.Start()
	for g.Status == game.StatusBidding {
		p := players[g.ActivePlayer]
		if err := p.send(g.Snapshot()); err != nil {
			return &moveError{player: p.id, err: fmt.Errorf("could not send state: %v", err)}
		}
		line, err := p.receive(timeout)
		if err != nil {
			return &moveError{player: p.id, err: err}
		}
		resp := string(trimNewline(line))

		a, err := game.ParseAction(line)
		if err != nil {
			return &moveError{player: p.id, response: resp, err: err}
		}
		round, item := g.Round, g.CurrentItem
		out, err := g.Apply(p.id, a)
		if err != nil {
			return &moveError{player: p.id, response: resp, err: err}
		}

		if a.Action == game.ActionBid {
			fmt.Printf("round %d (score %d): %s bids %d\n", round, item.Score, p.id, *a.Amount)
		} else {
			fmt.Printf("round %d (score %d): %s stops, %s takes it for $%d\n", round, item.Score, p.id, out.Winner, out.Price)
		}
	}
	return nil
}

func trimNewline(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
	return b
}

func main() {
	seed := flag.Uint64("seed", 0, "seed for the item scores (0 picks a random one)")
	timeout := flag.Duration("timeout", 5*time.Second, "time a player has to answer")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: %s [flags] <player1-binary> <player2-binary>\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(2)
	}

	if *seed == 0 {
		*seed = rand.Uint64()
	}
	fmt.Printf("seed %d\n", *seed)
	g := game.New(rand.New(rand.NewPCG(*seed, 0)))

	players := map[game.PlayerID]*player{}
	for i, id := range []game.PlayerID{game.Player1, game.Player2} {
		p, err := start(id, flag.Arg(i))
		if err != nil {
			for _, started := range players {
				started.stop()
			}
			fmt.Fprintf(os.Stderr, "%s: could not start %s: %v\n", id, flag.Arg(i), err)
			os.Exit(1)
		}
		players[id] = p
	}

	err := run(g, players, *timeout)
	if err != nil {
		// Tell the offending player what was wrong with its response.
		var me *moveError
		if errors.As(err, &me) {
			players[me.player].send(map[string]string{"status": "error", "error": me.err.Error()})
		}
	} else {
		final := g.Snapshot()
		for _, p := range players {
			p.send(final)
		}
	}
	for _, p := range players {
		p.stop()
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "game stopped: %v\n", err)
		os.Exit(1)
	}

	s1, s2 := g.Players[game.Player1].Score, g.Players[game.Player2].Score
	fmt.Printf("final score: player1 %d, player2 %d\n", s1, s2)
	if w := g.Winner(); w != "" {
		fmt.Printf("%s wins\n", w)
	} else {
		fmt.Println("draw")
	}
}
