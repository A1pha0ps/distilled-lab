package main

import "fmt"

type Transaction struct {
	ID          string
	Participants []string
	Decision    string
}

func (t *Transaction) Prepare() bool {
	// TODO: collect durable prepare acknowledgements from every participant.
	fmt.Printf("TODO prepare transaction %s\n", t.ID)
	return false
}

func main() { (&Transaction{ID: "tx-01", Participants: []string{"n-01", "n-02"}}).Prepare() }
