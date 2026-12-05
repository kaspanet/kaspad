package main

import (
	"testing"

	"github.com/kaspanet/kaspad/cmd/kaspawallet/libkaspawallet/serialization"
	"github.com/kaspanet/kaspad/domain/consensus/model/externalapi"
)

func TestSignatureProgress(t *testing.T) {
	tx := &serialization.PartiallySignedTransaction{Tx: &externalapi.DomainTransaction{}}
	for i := 0; i < 2; i++ {
		tx.Tx.Inputs = append(tx.Tx.Inputs, &externalapi.DomainTransactionInput{})
		tx.PartiallySignedInputs = append(tx.PartiallySignedInputs, &serialization.PartiallySignedInput{
			PrevOutput:           &externalapi.DomainTransactionOutput{ScriptPublicKey: &externalapi.ScriptPublicKey{}},
			MinimumSignatures:    2,
			PubKeySignaturePairs: []*serialization.PubKeySignaturePair{{}, {}, {}},
		})
	}
	serialize := func() []byte {
		t.Helper()
		data, err := serialization.SerializePartiallySignedTransaction(tx)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}

	for _, input := range tx.PartiallySignedInputs {
		input.PubKeySignaturePairs[0].Signature = []byte{1}
	}
	partial := serialize()
	tx.PartiallySignedInputs[0].PubKeySignaturePairs[1].Signature = []byte{2}
	uneven := serialize()
	tx.PartiallySignedInputs[1].PubKeySignaturePairs[1].Signature = []byte{2}
	complete := serialize()

	progress, fullySigned, err := signatureProgress([][]byte{complete, partial, uneven})
	want := "Transaction #1, signatures still needed per input: 0\n" +
		"Transaction #2, signatures still needed per input: 1\n" +
		"Transaction #3, signatures still needed per input: 0 to 1\n"
	if err != nil || fullySigned || progress != want {
		t.Fatalf("Unexpected batch progress %q, fully signed %t, error %v", progress, fullySigned, err)
	}
	_, fullySigned, err = signatureProgress([][]byte{complete})
	if err != nil || !fullySigned {
		t.Fatalf("Expected a complete transaction to be ready to broadcast, got %t, %v", fullySigned, err)
	}
}
