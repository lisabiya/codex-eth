package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultWallet = "0x4A03992472585A2e217D883875F8C5f425545385"
	usdcContract  = "0xA0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"
)

var publicRPCEndpoints = []string{
	"https://eth.llamarpc.com",
	"https://ethereum-rpc.publicnode.com",
	"https://cloudflare-eth.com",
	"https://rpc.flashbots.net",
}

type rpcReq struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      int           `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

type rpcResp struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Result  string `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func main() {
	wallet := defaultWallet
	if len(os.Args) > 1 {
		wallet = os.Args[1]
	}

	if !isHexAddress(wallet) {
		fmt.Fprintf(os.Stderr, "invalid EVM address: %s\n", wallet)
		os.Exit(1)
	}

	balanceRaw, endpoint, err := queryUSDCBalance(wallet)
	if err != nil {
		fmt.Fprintf(os.Stderr, "query failed: %v\n", err)
		os.Exit(1)
	}

	decimals, derr := queryTokenDecimals(endpoint, usdcContract)
	if derr != nil {
		decimals = 6
	}

	fmt.Printf("RPC endpoint: %s\n", endpoint)
	fmt.Printf("Wallet: %s\n", wallet)
	fmt.Printf("Token: USDC (%s)\n", usdcContract)
	fmt.Printf("Raw balance: %s\n", balanceRaw.String())
	fmt.Printf("Formatted balance: %s\n", formatUnits(balanceRaw, decimals))
}

func queryUSDCBalance(wallet string) (*big.Int, string, error) {
	calldata := "0x70a08231" + strings.Repeat("0", 24) + strings.TrimPrefix(strings.ToLower(wallet), "0x")
	for _, endpoint := range publicRPCEndpoints {
		result, err := ethCall(endpoint, usdcContract, calldata)
		if err != nil {
			continue
		}
		n, ok := new(big.Int).SetString(strings.TrimPrefix(result, "0x"), 16)
		if !ok {
			continue
		}
		return n, endpoint, nil
	}
	return nil, "", fmt.Errorf("all public RPC endpoints failed")
}

func queryTokenDecimals(endpoint, token string) (int, error) {
	result, err := ethCall(endpoint, token, "0x313ce567")
	if err != nil {
		return 0, err
	}
	n, ok := new(big.Int).SetString(strings.TrimPrefix(result, "0x"), 16)
	if !ok {
		return 0, fmt.Errorf("invalid decimals result: %s", result)
	}
	return int(n.Int64()), nil
}

func ethCall(endpoint, to, data string) (string, error) {
	payload := rpcReq{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "eth_call",
		Params: []interface{}{
			map[string]string{
				"to":   to,
				"data": data,
			},
			"latest",
		},
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf("http %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var out rpcResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if out.Error != nil {
		return "", fmt.Errorf("rpc %d: %s", out.Error.Code, out.Error.Message)
	}
	if out.Result == "" {
		return "", fmt.Errorf("empty result")
	}
	return out.Result, nil
}

func formatUnits(amount *big.Int, decimals int) string {
	if decimals <= 0 {
		return amount.String()
	}
	base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	intPart := new(big.Int).Div(amount, base)
	fracPart := new(big.Int).Mod(amount, base)

	frac := fracPart.String()
	if len(frac) < decimals {
		frac = strings.Repeat("0", decimals-len(frac)) + frac
	}
	frac = strings.TrimRight(frac, "0")
	if frac == "" {
		return intPart.String()
	}
	return intPart.String() + "." + frac
}

func isHexAddress(s string) bool {
	if len(s) != 42 || !strings.HasPrefix(s, "0x") {
		return false
	}
	for _, c := range s[2:] {
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') {
			continue
		}
		return false
	}
	return true
}
