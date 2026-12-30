// Command: wallet transfers as values that can be journalled, replayed, undone.
package main

import (
	"fmt"
	"maps"
)

func opening() *Wallets { return &Wallets{Balance: map[string]int{"alice": 100, "bob": 50}} }

// WITHOUT: mutate directly. A failure half way leaves the money nowhere.
func naiveTransfer(w *Wallets, from, to string, amt int) error {
	if err := (Debit{from, amt}).Execute(w); err != nil {
		return err
	}
	return Credit{to, amt}.Execute(w)
}

func total(w *Wallets) (sum int) {
	for _, b := range w.Balance {
		sum += b
	}
	return sum
}

func main() {
	fmt.Println("== WITHOUT: direct mutation ==")
	w := opening()
	fmt.Println("total before:", total(w))
	err := naiveTransfer(w, "alice", "bbo", 30) // typo in the recipient
	fmt.Printf("err=%v\nbalances=%v total=%d   <- money vanished, and no record of what ran\n",
		err, w.Balance, total(w))

	fmt.Println("\n== WITH: commands ==")
	in := &Invoker{W: opening()}
	for _, c := range []Command{
		Transfer("alice", "bob", 30),
		Transfer("alice", "bbo", 30), // fails, debit is compensated
		Transfer("bob", "alice", 500),
		Transfer("bob", "alice", 10),
	} {
		err := in.Do(c)
		fmt.Printf("%-40v balances=%v err=%v\n", c, in.W.Balance, err)
	}
	fmt.Println("journal:", in.Journal)

	rebuilt := opening()
	if err := Replay(rebuilt, in.Journal); err != nil {
		panic(err)
	}
	fmt.Println("replayed from journal equals live state:", maps.Equal(rebuilt.Balance, in.W.Balance))

	if err := in.UndoLast(); err != nil {
		panic(err)
	}
	fmt.Println("after undo:", in.W.Balance, "total:", total(in.W))
}
