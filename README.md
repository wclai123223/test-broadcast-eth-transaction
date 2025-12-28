# Ethereum Transaction Sender

A complete Go program that derives an Ethereum wallet from a seed phrase (mnemonic) and sends transactions from start to finish.

## Features

- ✅ Derives Ethereum wallet from BIP39 seed phrase
- ✅ Uses BIP44 derivation path (m/44'/60'/0'/0/0)
- ✅ Creates and signs transactions
- ✅ Sends transactions to Ethereum network (Mainnet or Testnet)
- ✅ Supports Sepolia, Goerli, Holesky testnets
- ✅ Waits for transaction confirmation
- ✅ Complete error handling
- ✅ Automatic explorer URL detection

## Prerequisites

- Go 1.21 or higher
- An Ethereum RPC endpoint (or use a public one)
- A valid seed phrase (mnemonic)
- Sufficient ETH balance for gas fees (testnet ETH for testnets)

## Installation

1. Clone or download this repository
2. Install dependencies:

```bash
go mod download
```

## Usage

### Environment Variables

You can set environment variables in two ways:

1. **Using a `.env` file** (recommended for development)
   - Copy `env.example` to `.env`
   - Fill in your values
   - The program will automatically load variables from `.env`

2. **Using shell environment variables** (recommended for production)

Available variables:

- `MNEMONIC`: Your BIP39 seed phrase (12 or 24 words) - **Required**
- `NETWORK`: Network to use - `sepolia`, `goerli`, `holesky`, or `mainnet` (optional, defaults to `sepolia` testnet)
- `RPC_URL`: Ethereum RPC endpoint (optional, defaults to public RPC for selected network)
- `TO_ADDRESS`: Recipient Ethereum address - **Required**
- `AMOUNT`: Amount to send in wei (optional, defaults to 0.001 ETH)

### Using .env File (Recommended)

1. Copy the example file:
   ```bash
   cp env.example .env
   ```

2. Edit `.env` and fill in your values:
   ```env
   MNEMONIC=your twelve word seed phrase here goes like this example
   TO_ADDRESS=0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb
   NETWORK=sepolia
   AMOUNT=1000000000000000
   ```

3. Run the program:
   ```bash
   go run main.go
   ```

### Using Environment Variables

**Windows (PowerShell):**
```powershell
# Using Sepolia testnet (default)
$env:MNEMONIC="your twelve word seed phrase here goes like this example"
$env:TO_ADDRESS="0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb"
$env:AMOUNT="1000000000000000"
$env:NETWORK="sepolia"
go run main.go
```

**Linux/Mac:**
```bash
# Using Sepolia testnet (default)
export MNEMONIC="your twelve word seed phrase here goes like this example"
export TO_ADDRESS="0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb"
export AMOUNT="1000000000000000"
export NETWORK="sepolia"
go run main.go
```

### Using Different Testnets

**Sepolia (Recommended):**
```bash
export NETWORK="sepolia"
```

**Goerli:**
```bash
export NETWORK="goerli"
```

**Holesky:**
```bash
export NETWORK="holesky"
```

**Mainnet:**
```bash
export NETWORK="mainnet"
```

### Using Your Own RPC Node

```bash
export RPC_URL="https://your-ethereum-node.com"
# Network will be auto-detected from the RPC endpoint
```

### Getting Testnet ETH

For testnets, you'll need testnet ETH (which has no real value):
- **Sepolia**: https://sepoliafaucet.com/
- **Goerli**: https://goerlifaucet.com/
- **Holesky**: https://holesky-faucet.pk910.de/

## How It Works

1. **Seed Phrase to Private Key**: Derives an Ethereum private key from a BIP39 mnemonic using the standard BIP44 derivation path
2. **Address Derivation**: Computes the Ethereum address from the private key
3. **Transaction Creation**: Creates a transaction with recipient, amount, and gas parameters
4. **Transaction Signing**: Signs the transaction with the private key using EIP-155
5. **Transaction Broadcasting**: Sends the signed transaction to the Ethereum network
6. **Confirmation**: Waits for and displays transaction receipt

## Security Warning

⚠️ **NEVER** commit your seed phrase or private keys to version control!

⚠️ This is example code. For production use:
- Use secure key management
- Validate all inputs
- Use environment variables or secure vaults
- Implement proper error handling
- Add rate limiting
- Use testnets for testing

## Dependencies

- `github.com/ethereum/go-ethereum`: Ethereum client library
- `github.com/tyler-smith/go-bip32`: BIP32 key derivation
- `github.com/tyler-smith/go-bip39`: BIP39 mnemonic support

## License

This is example code for educational purposes.

