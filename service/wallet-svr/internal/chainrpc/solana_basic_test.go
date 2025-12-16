package chainrpc

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/davecgh/go-spew/spew"
	"github.com/gagliardetto/solana-go"
	associatedtokenaccount "github.com/gagliardetto/solana-go/programs/associated-token-account"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/programs/token"

	"github.com/gagliardetto/solana-go/rpc"
	sendandconfirmtransaction "github.com/gagliardetto/solana-go/rpc/sendAndConfirmTransaction"
	"github.com/gagliardetto/solana-go/rpc/ws"
	"github.com/gagliardetto/solana-go/text"
	"github.com/stretchr/testify/assert"
)

var client *rpc.Client
var wsClient *ws.Client

// init client and wsClient
func setup() {
	client = rpc.New(rpc.LocalNet_RPC)
	var err error
	wsClient, err = ws.Connect(context.Background(), rpc.LocalNet_WS)
	if err != nil {
		panic(err)
	}
}

func TestSolanaBasic(t *testing.T) {
	setup()
	var (
		accountInitBal  uint64 = 2000000000
		account2InitBal uint64 = 1000000000
		transferAmount  uint64 = 999
	)

	ctx := context.Background()

	accounts, err := newAccountsAndAirdrop(ctx, accountInitBal, account2InitBal)
	if err != nil {
		t.Errorf("newAccountsAndAirdrop err: %v", err)
	}
	account := accounts[0]
	account2 := accounts[1]

	t.Logf("account publicKey: %v, privateKey: %v", account.PublicKey(), account.PrivateKey)
	t.Logf("account2 publicKey: %v, privateKey: %v", account2.PublicKey(), account2.PrivateKey)

	if err != nil {
		t.Errorf("new2AccountAndAirdrop err: %v", err)
	}

	// Get account balance
	balance2, err := client.GetBalance(ctx, account2.PublicKey(), rpc.CommitmentFinalized)
	if err != nil {
		t.Errorf("account2 GetBalance err: %v", err)
	}
	t.Logf("account2 balance: %v", balance2.Value)

	// Get latest blockhash
	blockhash, err := client.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		t.Errorf("client.GetLatestBlockhash err: %v", err)
	}
	t.Logf("latest blockhash: %v", blockhash.Value)
	tx, err := solana.NewTransaction([]solana.Instruction{
		system.NewTransferInstruction(transferAmount, account.PublicKey(), account2.PublicKey()).Build(),
	},
		blockhash.Value.Blockhash,
		solana.TransactionPayer(account.PublicKey()),
	)
	if err != nil {
		t.Errorf("solana.NewTransaction err: %v", err)
	}
	t.Logf("tx: %v", tx)

	sigs, err := tx.Sign(
		func(pubkey solana.PublicKey) *solana.PrivateKey {
			if pubkey == account.PublicKey() {
				return &account.PrivateKey
			}
			return nil
		},
	)
	if err != nil {
		t.Errorf("tx.Sign err: %v", err)
	}
	t.Logf("tx signature: %v", sigs)
	spew.Dump(tx)
	tx.EncodeTree(text.NewTreeEncoder(os.Stdout, "Transfer SOL"))

	sig, err := sendandconfirmtransaction.SendAndConfirmTransaction(ctx, client, wsClient, tx)
	if err != nil {
		t.Errorf("sendandconfirmtransaction.SendAndConfirmTransaction err: %v", err)
	}
	spew.Dump(sig)
	// Or just send the transaction WITHOUT waiting for confirmation:
	// sig, err := rpcClient.SendTransactionWithOpts(
	//   context.TODO(),
	//   tx,
	//   false,
	//   rpc.CommitmentFinalized,
	// )
	// if err != nil {
	//   panic(err)
	// }
	// spew.Dump(sig)

	bal2, err := client.GetBalance(ctx, account2.PublicKey(), rpc.CommitmentFinalized)
	if err != nil {
		t.Errorf("account2 GetBalance err: %v", err)
	}
	t.Logf("after transfer account2 balance: %v", bal2.Value)
	assert.Equal(t, account2InitBal+transferAmount, bal2.Value)

}

func TestSPLToken(t *testing.T) {
	setup()
	ctx := context.Background()
	accounts, err := newAccountsAndAirdrop(ctx, 9000000000, 9000000000)
	if err != nil {
		t.Errorf("new2AccountAndAirdrop err: %v", err)
	}
	payer1 := accounts[0]
	payer2 := accounts[1]
	// mintAcc1 := accounts[2]
	// mintAcc2 := accounts[3]
	payer1AddrBytes, _ := payer1.PublicKey().MarshalText()
	payer2AddrBytes, _ := payer2.PublicKey().MarshalText()
	t.Logf("payer1 %v, %v", payer1.PublicKey(), string(payer1AddrBytes))
	t.Logf("payer2 %v, %v", payer2.PublicKey(), string(payer2AddrBytes))
	mintAccount, err := newMintAccount(ctx, payer1)
	if err != nil {
		t.Errorf("newMintAccount err: %v", err)
	}
	mintAccountAddrBytes, _ := mintAccount.PublicKey().MarshalText()
	t.Logf("mintAccount %v addr %v", mintAccount.PublicKey(), string(mintAccountAddrBytes))
	ataPubKey1, err := newAtaAndInit(ctx, payer1, mintAccount)
	if err != nil {
		t.Errorf("newAtaAndInit err: %v", err)
	}
	t.Logf("payer1 ataPubKey %v", ataPubKey1)
	mintAmount := uint64(2000000)
	err = mint(ctx, mintAmount, mintAccount.PublicKey(), ataPubKey1, payer1.PublicKey(), payer1)
	if err != nil {
		t.Errorf("mint 1 err: %v", err)
	}
	balance, err := client.GetTokenAccountBalance(ctx, ataPubKey1, rpc.CommitmentFinalized)
	if err != nil {
		t.Errorf("GetTokenAccountBalance err: %v", err)
	}
	t.Logf("payer1 ataPubKey %v balance %v", ataPubKey1, balance.Value)
	// assert.Equal(t, mintAmount, balance.Value)

	ataPubKey2, err := newAtaAndInit(ctx, payer2, mintAccount)
	if err != nil {
		t.Errorf("newAtaAndInit err: %v", err)
	}
	t.Logf("payer2 ataPubKey %v", ataPubKey2)
	transferAmount := uint64(99)
	transferInst := token.NewTransferInstruction(transferAmount, ataPubKey1, ataPubKey2, payer1.PublicKey(), nil)
	instructions := []solana.Instruction{
		transferInst.Build(),
	}
	err = sendAndConfirmTx(ctx, instructions, payer1)
	if err != nil {
		t.Errorf("NewTransferInstruction sendAndConfirmTx err: %v", err)
	}
	balance, err = client.GetTokenAccountBalance(ctx, ataPubKey2, rpc.CommitmentFinalized)
	if err != nil {
		t.Errorf("GetTokenAccountBalance err: %v", err)
	}
	t.Logf("payer2 ataPubKey %v balance %v", ataPubKey2, balance.Value)
	// assert.Equal(t, transferAmount, balance.Value)

}

func newMintAccount(ctx context.Context, payer *solana.Wallet) (*solana.Wallet, error) {

	rent, err := client.GetMinimumBalanceForRentExemption(ctx, uint64(1024*9), rpc.CommitmentFinalized)
	if err != nil {
		return nil, err
	}
	mintAcc := solana.NewWallet()
	createAccountInst := system.NewCreateAccountInstruction(rent, token.MINT_SIZE, solana.TokenProgramID,
		payer.PublicKey(), mintAcc.PublicKey())

	initMintInst := token.NewInitializeMint2Instruction(6, payer.PublicKey(), payer.PublicKey(), mintAcc.PublicKey())
	instructions := []solana.Instruction{
		createAccountInst.Build(),
		initMintInst.Build(),
	}
	err = sendAndConfirmTx(ctx, instructions, payer, mintAcc)
	if err != nil {
		return nil, err
	}
	return mintAcc, nil
}

func newAtaAndInit(ctx context.Context, payer *solana.Wallet, mintAcc *solana.Wallet) (solana.PublicKey, error) {
	associatedTokenAddr, _, err := solana.FindAssociatedTokenAddress(payer.PublicKey(), mintAcc.PublicKey())
	if err != nil {
		return solana.PublicKey{}, err
	}

	createATAInst := associatedtokenaccount.NewCreateInstruction(payer.PublicKey(), payer.PublicKey(), mintAcc.PublicKey())
	instructions := []solana.Instruction{
		createATAInst.Build(),
	}
	err = sendAndConfirmTx(ctx, instructions, payer, mintAcc)
	if err != nil {
		return solana.PublicKey{}, err
	}
	return associatedTokenAddr, nil
}

func mint(ctx context.Context, amount uint64,
	mint solana.PublicKey,
	destination solana.PublicKey,
	authority solana.PublicKey,
	payer *solana.Wallet,
) error {

	mintInst := token.NewMintToInstruction(amount, mint, destination, authority, nil)
	instructions := []solana.Instruction{
		mintInst.Build(),
	}

	return sendAndConfirmTx(ctx, instructions, payer)
}

func sendAndConfirmTx(ctx context.Context, instructions []solana.Instruction, signers ...*solana.Wallet) error {
	blockhash, err := client.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return err
	}

	// Use the first signer as transaction payer
	if len(signers) == 0 {
		return fmt.Errorf("at least one signer required")
	}
	payer := signers[0]

	tx, err := solana.NewTransaction(instructions, blockhash.Value.Blockhash, solana.TransactionPayer(payer.PublicKey()))
	if err != nil {
		return err
	}
	fmt.Printf("sendAndConfirmTx tx: %v \n", tx)

	_, err = tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		for _, signer := range signers {
			if key == signer.PublicKey() {
				return &signer.PrivateKey
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	sig, err := sendandconfirmtransaction.SendAndConfirmTransaction(ctx, client, wsClient, tx)
	if err != nil {
		return err
	}
	fmt.Printf("tx signature: %v\n", sig.String())
	return nil
}

func newAccountsAndAirdrop(ctx context.Context, amounts ...uint64) ([]*solana.Wallet, error) {
	minBal, err := client.GetMinimumBalanceForRentExemption(ctx, uint64(1024*9), rpc.CommitmentFinalized)
	if err != nil {
		return nil, err
	}
	accounts := make([]*solana.Wallet, 0, len(amounts))

	for _, amount := range amounts {
		if amount > 0 && amount < minBal {
			return nil, fmt.Errorf("amount %v is less than minBal %v", amount, minBal)
		}
		account := solana.NewWallet()
		accounts = append(accounts, account)
		if amount > 0 {
			sig, err := client.RequestAirdrop(ctx, account.PublicKey(), amount, rpc.CommitmentFinalized)
			if err != nil {
				return nil, err
			}
			_, err = sendandconfirmtransaction.WaitForConfirmation(ctx, wsClient, sig, nil)
			if err != nil {
				return nil, err
			}
		}
	}

	return accounts, nil
}
