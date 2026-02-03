package main

import (
	"errors"
	"fmt"

	"github.com/clarkkiee/bril/bril"
)

func main() {
	// ===== INIT (simulate environment) =====
	bril.Init(bril.Config{
		Debug: true,
	})

	// ===== REGISTER HOOK =====
	bril.RegisterHook(func(e *bril.Error) {
		fmt.Println("HOOK CALLED")
		fmt.Println("fingerprint: ", e.Fingerprint())
	})

	// ===== CREATE RAW ERROR =====
	err := simulateError()

	// ===== WRAP ERROR =====
	be := bril.Wrap(
		err,
		bril.CodeInternal,
		bril.SeverityError,
		bril.WithContext("user_id", 12),
		bril.WithContext("operation", "update_profile"),
		bril.WithStatus(500),
	)

	// ===== PRINT BASIC INFO =====
	fmt.Println("message  :", be.Error())
	fmt.Println("code     :", be.Code())
	fmt.Println("severity :", be.Severity())
	fmt.Println("status   :", be.Status())

	// ===== PRINT EXPOSED OUTPUT =====
	fmt.Println("\n--- EXPOSE ---")
	exposed := be.Expose()
	for k, v := range exposed {
		fmt.Printf("%s: %+v\n", k, v)
	}

	// ===== MATCHING =====
	fmt.Println("\n--- MATCH ---")
	fmt.Println("is internal?", bril.Is(be, bril.CodeInternal))
	fmt.Println("is notfound?", bril.Is(be, bril.CodeNotFound))
}

func simulateError() error {
	return errors.New("database timeout")
}
