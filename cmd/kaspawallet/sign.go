package main

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"os"
	"strings"

	"github.com/kaspanet/kaspad/cmd/kaspawallet/daemon/server"
	"github.com/kaspanet/kaspad/cmd/kaspawallet/keys"
	"github.com/kaspanet/kaspad/cmd/kaspawallet/libkaspawallet"
	"github.com/kaspanet/kaspad/cmd/kaspawallet/libkaspawallet/serialization"
	"github.com/pkg/errors"
)

func sign(conf *signConfig) error {
	if conf.Transaction == "" && conf.TransactionFile == "" {
		return errors.Errorf("Either --transaction or --transaction-file is required")
	}
	if conf.Transaction != "" && conf.TransactionFile != "" {
		return errors.Errorf("Both --transaction and --transaction-file cannot be passed at the same time")
	}

	keysFile, err := keys.ReadKeysFile(conf.NetParams(), conf.KeysFile)
	if err != nil {
		return err
	}
	if len(keysFile.EncryptedMnemonics) == 0 {
		return errors.New("this wallet is watch-only. Choose a signer's keys file with --keys-file")
	}

	if len(conf.Password) == 0 {
		conf.Password = keys.GetPassword("Password:")
	}
	privateKeys, err := keysFile.DecryptMnemonics(conf.Password)
	if err != nil {
		return err
	}

	transactionsHex := conf.Transaction
	if conf.TransactionFile != "" {
		transactionHexBytes, err := ioutil.ReadFile(conf.TransactionFile)
		if err != nil {
			return errors.Wrapf(err, "Could not read hex from %s", conf.TransactionFile)
		}
		transactionsHex = strings.TrimSpace(string(transactionHexBytes))
	}
	partiallySignedTransactions, err := server.DecodeTransactionsFromHex(transactionsHex)
	if err != nil {
		return err
	}

	updatedPartiallySignedTransactions := make([][]byte, len(partiallySignedTransactions))
	addedSignatures := false
	for i, partiallySignedTransaction := range partiallySignedTransactions {
		updatedPartiallySignedTransactions[i], err =
			libkaspawallet.Sign(conf.NetParams(), privateKeys, partiallySignedTransaction, keysFile.ECDSA)
		if err != nil {
			return errors.Wrapf(err, "could not sign transaction #%d", i+1)
		}
		if !bytes.Equal(partiallySignedTransaction, updatedPartiallySignedTransactions[i]) {
			addedSignatures = true
		}
	}

	progress, fullySigned, err := signatureProgress(updatedPartiallySignedTransactions)
	if err != nil {
		return err
	}
	if !addedSignatures {
		if fullySigned {
			return errors.New("no signatures added: already fully signed and ready to broadcast")
		}
		return errors.New("this wallet has already signed. Choose another cosigner's keys file with --keys-file")
	}
	fmt.Fprint(os.Stderr, progress)
	if fullySigned {
		fmt.Fprintln(os.Stderr, "Fully signed and ready to broadcast")
	}
	fmt.Println(server.EncodeTransactionsToHex(updatedPartiallySignedTransactions))
	return nil
}

func signatureProgress(transactions [][]byte) (string, bool, error) {
	var progress strings.Builder
	fullySigned := true
	for i, transaction := range transactions {
		tx, err := serialization.DeserializePartiallySignedTransaction(transaction)
		if err != nil {
			return "", false, err
		}
		var minMissing, maxMissing uint32
		for j, input := range tx.PartiallySignedInputs {
			missing := input.MissingSignatures()
			if j == 0 || missing < minMissing {
				minMissing = missing
			}
			maxMissing = max(maxMissing, missing)
		}
		if maxMissing > 0 {
			fullySigned = false
		}
		fmt.Fprintf(&progress, "Transaction #%d, signatures still needed per input: %d", i+1, minMissing)
		if minMissing != maxMissing {
			fmt.Fprintf(&progress, " to %d", maxMissing)
		}
		progress.WriteByte('\n')
	}

	return progress.String(), fullySigned, nil
}
