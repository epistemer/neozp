package idparams

import "fmt"

type Action string

const Sell Action = "store.sell"

func record(action string, n int)      {}
func recordTyped(action Action, n int) {}
func note(reason string)               {}

func uses() {
	record("store.sell", 1) // want `"store.sell" passed as action to record; declare it and give action a declared type`
	recordTyped(Sell, 1)
	note("customer asked")
	fmt.Println("action")
}
