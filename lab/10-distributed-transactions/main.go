package main

import (
	"fmt"

	"distilled/go-lab/framework"
)

type Transaction struct {
	ID           string
	Participants []string
	Decision     string
	Network      *framework.Network
}

func (t *Transaction) Prepare() bool {
	// TODO: collect durable prepare acknowledgements from every participant.
	for _, participant := range t.Participants {
		if t.Network != nil {
			t.Network.Send(t.ID, participant, "Prepare", "transaction")
		}
	}
	fmt.Printf("TODO prepare transaction %s\n", t.ID)
	return false
}

func main() {
	(&Transaction{ID: "tx-01", Participants: []string{"n-01", "n-02"}, Network: framework.NewNetwork(framework.ConsoleSink{})}).Prepare()
}
