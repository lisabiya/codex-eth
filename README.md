# ETH 地址余额查询 API 调研（免费/公开）

日期：2026-02-27（美国时间）  
目标：收集可查询 ETH 地址余额（含 ERC-20/USDC）的免费公开 API 节点。

## A. 免注册可直接用（公共 RPC）

1. LlamaNodes Public RPC（Ethereum）
   - 端点：`https://eth.llamarpc.com`
   - 官方站点：https://llamanodes.com/

2. PublicNode（Ethereum）
   - 端点：`https://ethereum-rpc.publicnode.com`
   - 官方文档：https://www.publicnode.com/

3. Cloudflare Ethereum Gateway
   - 端点：`https://cloudflare-eth.com`
   - 官方文档：https://developers.cloudflare.com/web3/ethereum-gateway/

4. Flashbots Protect RPC（兼容标准 JSON-RPC 读请求）
   - 端点：`https://rpc.flashbots.net`
   - 官方文档：https://docs.flashbots.net/flashbots-protect/quick-start

## B. 免费套餐（通常需 API Key）

1. Etherscan API（含 `tokenbalance`）
   - 文档：https://docs.etherscan.io/

2. Blockscout API（地址/代币余额）
   - 文档：https://docs.blockscout.com/

3. Alchemy（Ethereum JSON-RPC + Token API）
   - 文档：https://docs.alchemy.com/reference/alchemy-gettokenbalances
   - 定价：https://www.alchemy.com/pricing

4. Infura / MetaMask Services（Ethereum JSON-RPC）
   - 文档：https://docs.metamask.io/services/reference/ethereum/json-rpc-methods/
   - 定价：https://www.infura.io/pricing

5. QuickNode（Ethereum Endpoint）
   - 文档：https://www.quicknode.com/docs/ethereum
   - 定价：https://www.quicknode.com/pricing

6. Ankr RPC（Ethereum）
   - 文档：https://www.ankr.com/docs/rpc-service/chains/chains-api/ethereum/
   - 定价：https://www.ankr.com/rpc/pricing/

7. Chainbase API（Token/Address 数据）
   - 文档：https://docs.chainbase.com/
   - 定价：https://chainbase.com/pricing

8. Moralis（Wallet Token Balances）
   - 文档：https://docs.moralis.com/web3-data-api/evm/reference/get-wallet-token-balances-price
   - 定价：https://moralis.com/pricing/

9. Covalent（Balances API）
   - 文档：https://www.covalenthq.com/docs/api/
   - 定价：https://www.covalenthq.com/pricing/

10. Ethplorer（Token Balance API，含免费 key）
    - 文档：https://github.com/EverexIO/Ethplorer/wiki/Ethplorer-API

## Demo（Go）

本仓库 `main.go` 通过标准 JSON-RPC `eth_call` 调 `USDC.balanceOf(address)`，默认查询：

- 地址：`0x4A03992472585A2e217D883875F8C5f425545385`
- 主网 USDC 合约：`0xA0b86991c6218b36c1d19d4a2e9eb0ce3606eb48`

它会自动轮询多个公共 RPC，谁可用就用谁。

运行：

```bash
go run .
```

指定地址：

```bash
go run . 0xYourAddress
```

