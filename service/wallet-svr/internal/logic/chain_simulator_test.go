package logic

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"sync"
	"testing"
	"time"
)

// Transaction 交易结构
type Transaction struct {
	Hash  string
	From  string
	To    string
	Value int64
}

// Block 区块结构
type Block struct {
	BlockHash    string
	BlockNumber  int64
	Timestamp    int64
	Transactions []Transaction
}

// Blockchain 区块链
type Blockchain struct {
	blocks        []Block
	mu            sync.Mutex
	currentNumber int64
}

// NewBlockchain 创建新区块链
func NewBlockchain() *Blockchain {
	return &Blockchain{
		blocks: make([]Block, 0),
	}
}

// generateRandomAddress 生成随机地址
func generateRandomAddress() string {
	b := make([]byte, 20)
	_, _ = rand.Read(b)
	return "0x" + hex.EncodeToString(b)
}

// generateRandomTransaction 生成随机交易
func generateRandomTransaction() Transaction {
	return Transaction{
		Hash:  hex.EncodeToString([]byte(fmt.Sprint(time.Now().UnixNano()))),
		From:  generateRandomAddress(),
		To:    generateRandomAddress(),
		Value: newRandInt(1000),
	}
}

// newRandInt 生成随机整数
func newRandInt(max int64) int64 {
	n, _ := rand.Int(rand.Reader, big.NewInt(max))
	return n.Int64()
}

// AddBlock 添加新区块
func (bc *Blockchain) AddBlock() {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	transactions := make([]Transaction, 3)
	for i := 0; i < 3; i++ {
		transactions[i] = generateRandomTransaction()
	}

	block := Block{
		BlockHash:    hex.EncodeToString([]byte(fmt.Sprint(time.Now().UnixNano()))),
		BlockNumber:  bc.currentNumber,
		Timestamp:    time.Now().Unix(),
		Transactions: transactions,
	}

	bc.blocks = append(bc.blocks, block)
	bc.currentNumber++
	fmt.Printf("new block %+v \n", block)
}

// ScanBlocks 扫描新区块
func (bc *Blockchain) ScanBlocks(lastScanned int64) (int64, []Block) {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	var newBlocks []Block
	if int(lastScanned+1) < len(bc.blocks) {
		newBlocks = bc.blocks[lastScanned+1:]
	}
	return bc.currentNumber - 1, newBlocks
}

// StartBlockProducer 启动区块生成器
func (bc *Blockchain) StartBlockProducer(stop <-chan struct{}, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			bc.AddBlock()
			fmt.Printf("Produced block #%d\n", bc.currentNumber)
		case <-stop:
			return
		}
	}
}

// StartBlockScanner 启动区块扫描器
func (bc *Blockchain) StartBlockScanner(stop <-chan struct{}, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var lastScanned int64 = -1

	for {
		select {
		case <-ticker.C:
			newLast, blocks := bc.ScanBlocks(lastScanned)
			if len(blocks) > 0 {
				fmt.Printf("Scanned blocks from #%d to #%d\n", lastScanned+1, newLast)
				for _, b := range blocks {
					fmt.Printf("  Block #%d (%s) has %d transactions\n",
						b.BlockNumber, b.BlockHash[:8], len(b.Transactions))
				}
				lastScanned = newLast
			}
		case <-stop:
			return
		}
	}
}

// TestBlockchain 单元测试
func TestBlockchain(t *testing.T) {
	bc := NewBlockchain()
	stop := make(chan struct{})

	// 缩短时间间隔以便测试
	go func() {
		bc.StartBlockProducer(stop, 1*time.Second)
	}()

	go func() {
		bc.StartBlockScanner(stop, 3*time.Second)
	}()

	// 运行测试
	time.Sleep(30 * time.Second)
	close(stop)

	bc.mu.Lock()
	defer bc.mu.Unlock()
	if len(bc.blocks) < 5 {
		t.Errorf("Expected at least 5 blocks, got %d", len(bc.blocks))
	}
}

// 示例运行（main函数）
/*
func main() {
	bc := NewBlockchain()
	stop := make(chan struct{})

	go bc.StartBlockProducer(stop, 1*time.Second)
	go bc.StartBlockScanner(stop, 10*time.Second)

	// 运行1分钟后停止
	time.Sleep(1 * time.Minute)
	close(stop)
	fmt.Println("Blockchain simulation stopped")
}
*/
