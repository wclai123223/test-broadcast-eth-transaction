package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
	"github.com/tyler-smith/go-bip32"
	"github.com/tyler-smith/go-bip39"
	"golang.org/x/crypto/sha3"
)

// DerivePrivateKeyFromSeed derives an Ethereum private key from a seed phrase
//
// This function uses BIP32 hierarchical deterministic (HD) key derivation.
// Each key in the derivation path has two components:
//  1. Private Key (32 bytes) - Used for signing transactions
//  2. Chain Code (32 bytes) - Used for secure child key derivation
//
// Chain Code Purpose:
//   - Provides additional entropy (256 bits) for key derivation
//   - Prevents key recovery attacks (compromised child key doesn't reveal parent)
//   - Enables secure hierarchical key derivation
//   - Allows deriving child public keys from parent public keys
//
// The chain code is automatically handled by the go-bip32 library.
// See CHAIN_CODE_EXPLAINED.md for detailed explanation.
func DerivePrivateKeyFromSeed(mnemonic string, accountIndex uint32) (*ecdsa.PrivateKey, error) {
	// Validate mnemonic
	if !bip39.IsMnemonicValid(mnemonic) {
		return nil, fmt.Errorf("invalid mnemonic phrase")
	}

	// Generate seed from mnemonic
	seed := bip39.NewSeed(mnemonic, "")

	// Create master key (BIP32 Root Key)
	// This is the "BIP32 Root Key" shown in the BIP39 tool (iancoleman.io/bip39)
	// The master key is the root of the entire HD wallet hierarchy
	// This generates both:
	//   - Master Private Key (32 bytes)
	//   - Master Chain Code (32 bytes)
	// Together they form the "Extended Private Key" (xprv format)
	// The chain code is used internally for secure child key derivation
	// See MASTER_KEY_EXPLAINED.md for detailed explanation
	masterKey, err := bip32.NewMasterKey(seed)
	if err != nil {
		return nil, fmt.Errorf("failed to create master key: %v", err)
	}

	// Derive path: m/44'/60'/0'/0/accountIndex
	// 44' = BIP44 purpose
	// 60' = Ethereum coin type
	// 0' = account
	// 0 = change (external)
	// accountIndex = address index

	// Derive m/44'
	purposeKey, err := masterKey.NewChildKey(bip32.FirstHardenedChild + 44)
	if err != nil {
		return nil, fmt.Errorf("failed to derive purpose: %v", err)
	}

	// Derive m/44'/60'
	coinTypeKey, err := purposeKey.NewChildKey(bip32.FirstHardenedChild + 60)
	if err != nil {
		return nil, fmt.Errorf("failed to derive coin type: %v", err)
	}

	// Derive m/44'/60'/0'
	accountKey, err := coinTypeKey.NewChildKey(bip32.FirstHardenedChild + 0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive account: %v", err)
	}

	// Derive m/44'/60'/0'/0
	changeKey, err := accountKey.NewChildKey(0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive change: %v", err)
	}

	// Derive m/44'/60'/0'/0/accountIndex
	addressKey, err := changeKey.NewChildKey(accountIndex)
	if err != nil {
		return nil, fmt.Errorf("failed to derive address: %v", err)
	}

	// Convert to ECDSA private key
	privateKey, err := crypto.ToECDSA(addressKey.Key)
	if err != nil {
		return nil, fmt.Errorf("failed to convert to ECDSA: %v", err)
	}

	return privateKey, nil
}

// DeriveAddressFromExtendedPublicKey demonstrates how chain code enables
// deriving child public keys and addresses WITHOUT needing the private key
//
// This shows the power of chain code:
// 1. Start with extended public key (public key + chain code)
// 2. Derive child extended public keys (no private key needed!)
// 3. Generate Ethereum addresses from those public keys
//
// This enables watch-only wallets and secure address generation
func DeriveAddressFromExtendedPublicKey(mnemonic string, accountIndex uint32) (common.Address, error) {
	// Step 1: Create master extended private key from seed
	seed := bip39.NewSeed(mnemonic, "")
	masterPrivateKey, err := bip32.NewMasterKey(seed)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to create master key: %v", err)
	}

	// Step 2: Derive the hardened path (m/44'/60'/0') - needs private key
	// Note: Hardened derivation requires private key
	// But once we have extended public key at m/44'/60'/0',
	// we can derive all addresses at m/44'/60'/0'/0/* using only public key!

	// Derive m/44' (hardened - needs private key)
	purposePrivateKey, err := masterPrivateKey.NewChildKey(bip32.FirstHardenedChild + 44)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to derive purpose: %v", err)
	}

	// Derive m/44'/60' (hardened - needs private key)
	coinTypePrivateKey, err := purposePrivateKey.NewChildKey(bip32.FirstHardenedChild + 60)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to derive coin type: %v", err)
	}

	// Derive m/44'/60'/0' (hardened - needs private key)
	accountPrivateKey, err := coinTypePrivateKey.NewChildKey(bip32.FirstHardenedChild + 0)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to derive account: %v", err)
	}

	// Step 3: Extract extended public key at account level
	// From this point, we can derive child public keys WITHOUT the private key!
	// This is the power of chain code!
	accountPublicKey := accountPrivateKey.PublicKey()

	// Step 4: From here, we can use ONLY the extended public key!
	// Derive m/44'/60'/0'/0 (non-hardened - can use public key!)
	changePublicKey, err := accountPublicKey.NewChildKey(0)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to derive change: %v", err)
	}

	// Derive m/44'/60'/0'/0/accountIndex (non-hardened - can use public key!)
	addressPublicKey, err := changePublicKey.NewChildKey(accountIndex)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to derive address: %v", err)
	}

	// Step 5: Get the public key bytes
	// Note: go-bip32 returns compressed public key (33 bytes)
	// For Ethereum, we need uncompressed (65 bytes: 0x04 + X + Y)
	// We need to decompress it or convert to ECDSA format
	publicKeyBytes := addressPublicKey.Key

	// Step 6: Convert compressed public key to ECDSA public key
	// go-bip32 returns compressed format, we need to decompress for Ethereum
	publicKeyECDSA, err := crypto.DecompressPubkey(publicKeyBytes)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to decompress public key: %v", err)
	}

	// Step 7: Generate Ethereum address from public key
	address := GetAddressFromPublicKey(publicKeyECDSA)

	return address, nil
}

// GetAddressFromPublicKey derives Ethereum address directly from a public key
// This is used when you have a public key (from extended public key derivation)
func GetAddressFromPublicKey(publicKey *ecdsa.PublicKey) common.Address {
	// Convert public key to bytes (uncompressed format)
	publicKeyBytes := crypto.FromECDSAPub(publicKey)

	// Hash with Keccak-256 (skip the 0x04 prefix)
	hash := sha3.NewLegacyKeccak256()
	hash.Write(publicKeyBytes[1:]) // Remove 0x04, hash X + Y (64 bytes)

	// Get hash result and take last 20 bytes
	hashResult := hash.Sum(nil)
	addressBytes := hashResult[12:] // Take last 20 bytes

	return common.BytesToAddress(addressBytes)
}

// GetAddressFromPrivateKey derives the Ethereum address from a private key
//
// Ethereum Address Generation Process:
//
//  1. Private Key (64 bytes / 256 bits) - This is your secret key
//     Example: 0x1234...abcd (keep this secret!)
//
//  2. Public Key (65 bytes uncompressed) - Derived from private key using ECDSA
//     Format: 0x04 + X coordinate (32 bytes) + Y coordinate (32 bytes)
//     The 0x04 prefix indicates uncompressed format
//     Example: 0x04a1b2c3...x9y8z7 (this is public, can be shared)
//
//     DETAILED EXPLANATION:
//     - 0x04 is a format indicator meaning "uncompressed public key"
//     - X coordinate: 32 bytes representing the X value of a point on the elliptic curve
//     - Y coordinate: 32 bytes representing the Y value of a point on the elliptic curve
//     - The public key is a POINT (X, Y) on the secp256k1 elliptic curve
//     - This point is calculated as: PublicKey = PrivateKey × GeneratorPoint
//     - Total structure: [0x04][X: 32 bytes][Y: 32 bytes] = 65 bytes
//     - See PUBLIC_KEY_EXPLAINED.md for complete details
//
//  3. Remove the 0x04 prefix - We only need the X and Y coordinates
//     Result: 64 bytes (X: 32 bytes + Y: 32 bytes)
//
//  4. Keccak-256 Hash - Hash the 64 bytes using Keccak-256 (not SHA-256!)
//     Keccak-256 produces a 32-byte hash
//     This is Ethereum's preferred hashing algorithm
//
//  5. Take the last 20 bytes (rightmost 20 bytes) of the hash
//     Ethereum addresses are 20 bytes = 40 hex characters
//     We take bytes [12:32] from the 32-byte hash (last 20 bytes)
//
//  6. Format as Ethereum address - Add 0x prefix
//     Final result: 0x + 40 hex characters = 42 characters total
//     Example: 0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb
//
// Why this process?
// - One-way: You can't reverse the address to get the public key
// - Deterministic: Same private key always produces same address
// - Secure: Cryptographically secure hashing
// - Compact: 20 bytes is shorter than full public key (65 bytes)
func GetAddressFromPrivateKey(privateKey *ecdsa.PrivateKey) common.Address {
	// Step 1: Extract the public key from the private key
	// ECDSA allows deriving public key from private key (one-way relationship)
	publicKey := privateKey.Public()

	// Step 2: Cast to ECDSA public key type
	// The Public() method returns an interface, we need the concrete type
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("error casting public key to ECDSA")
	}

	// Step 3: Convert public key to bytes (uncompressed format)
	// Format: [0x04] + [X coordinate: 32 bytes] + [Y coordinate: 32 bytes] = 65 bytes total
	// The 0x04 byte indicates uncompressed point format
	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)
	// publicKeyBytes now contains: [0x04, X[0], X[1], ..., X[31], Y[0], Y[1], ..., Y[31]]

	// Step 4: Create Keccak-256 hasher
	// Keccak-256 is NOT the same as SHA-256!
	// Ethereum uses Keccak-256 (part of SHA-3 family)
	hash := sha3.NewLegacyKeccak256()

	// Step 5: Hash the public key bytes (excluding the 0x04 prefix)
	// We skip the first byte (index 0) which is 0x04
	// We hash only the X and Y coordinates (64 bytes total)
	hash.Write(publicKeyBytes[1:]) // Remove the 0x04 prefix, hash the remaining 64 bytes

	// Step 6: Get the hash result (32 bytes)
	hashResult := hash.Sum(nil)
	// hashResult is 32 bytes: [byte0, byte1, ..., byte31]

	// Step 7: Take the last 20 bytes (rightmost 20 bytes) as the address
	// We take bytes from index 12 to 32 (20 bytes total)
	// This is the Ethereum address format: 20 bytes = 40 hex characters
	addressBytes := hashResult[12:] // Take last 20 bytes: [byte12, byte13, ..., byte31]

	// Step 8: Convert to Ethereum address format
	// This adds the 0x prefix and formats as hex string
	return common.BytesToAddress(addressBytes)
}

// ExplainPublicKeyFormat provides a detailed explanation of the public key structure
// This helps understand what 0x04 + X + Y means
func ExplainPublicKeyFormat(privateKey *ecdsa.PrivateKey) {
	fmt.Println("\n=== Understanding Public Key Format (0x04 + X + Y) ===")
	fmt.Println()

	// Get public key
	publicKey := privateKey.Public()
	publicKeyECDSA, _ := publicKey.(*ecdsa.PublicKey)
	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)

	fmt.Println("PUBLIC KEY STRUCTURE (65 bytes total):")
	fmt.Println("┌─────────────────────────────────────────────────────────────────────┐")
	fmt.Println("│ Byte 0: 0x04 (Format Indicator)                                     │")
	fmt.Println("│ Bytes 1-32: X Coordinate (32 bytes = 256 bits)                      │")
	fmt.Println("│ Bytes 33-64: Y Coordinate (32 bytes = 256 bits)                      │")
	fmt.Println("└─────────────────────────────────────────────────────────────────────┘")
	fmt.Println()

	// Show the 0x04 prefix
	fmt.Printf("1. FORMAT BYTE (0x04):\n")
	fmt.Printf("   Value: 0x%02x\n", publicKeyBytes[0])
	fmt.Printf("   Meaning: 'This is an uncompressed public key'\n")
	fmt.Printf("   Why 0x04? It's the standard format indicator defined in SEC 1\n")
	fmt.Printf("   - 0x04 = Uncompressed (full X and Y coordinates)\n")
	fmt.Printf("   - 0x02 = Compressed, Y is even (not used in Ethereum)\n")
	fmt.Printf("   - 0x03 = Compressed, Y is odd (not used in Ethereum)\n")
	fmt.Println()

	// Show X coordinate
	xCoordinate := publicKeyBytes[1:33]
	fmt.Printf("2. X COORDINATE (32 bytes):\n")
	fmt.Printf("   Value: 0x%x\n", xCoordinate)
	fmt.Printf("   Size: %d bytes = %d bits\n", len(xCoordinate), len(xCoordinate)*8)
	fmt.Printf("   Meaning: The X value of a point on the elliptic curve (secp256k1)\n")
	fmt.Printf("   Range: 0 to 2^256 - 1 (a very large number!)\n")
	fmt.Printf("   This is calculated from: PublicKey = PrivateKey × GeneratorPoint\n")
	fmt.Println()

	// Show Y coordinate
	yCoordinate := publicKeyBytes[33:65]
	fmt.Printf("3. Y COORDINATE (32 bytes):\n")
	fmt.Printf("   Value: 0x%x\n", yCoordinate)
	fmt.Printf("   Size: %d bytes = %d bits\n", len(yCoordinate), len(yCoordinate)*8)
	fmt.Printf("   Meaning: The Y value of a point on the elliptic curve (secp256k1)\n")
	fmt.Printf("   Range: 0 to 2^256 - 1 (a very large number!)\n")
	fmt.Printf("   Together with X, this point (X, Y) uniquely identifies your public key\n")
	fmt.Println()

	// Show the relationship
	fmt.Println("MATHEMATICAL RELATIONSHIP:")
	fmt.Println("  The point (X, Y) satisfies the elliptic curve equation:")
	fmt.Println("  Y² = X³ + 7  (mod p)  [secp256k1 curve]")
	fmt.Println()
	fmt.Println("  Private Key (k) → Public Key Point (X, Y):")
	fmt.Println("  PublicKey = k × GeneratorPoint")
	fmt.Println()

	// Show the complete structure
	fmt.Println("COMPLETE BYTE STRUCTURE:")
	fmt.Printf("  [0x%02x", publicKeyBytes[0])
	for i := 1; i < 33; i++ {
		if i == 1 {
			fmt.Printf(" %02x", publicKeyBytes[i])
		} else if i == 32 {
			fmt.Printf(" ... %02x]  ← End of X coordinate\n", publicKeyBytes[i])
		} else if i < 5 {
			fmt.Printf(" %02x", publicKeyBytes[i])
		}
	}
	fmt.Printf("  [%02x", publicKeyBytes[33])
	for i := 34; i < 65; i++ {
		if i == 34 {
			fmt.Printf(" %02x", publicKeyBytes[i])
		} else if i == 64 {
			fmt.Printf(" ... %02x]  ← End of Y coordinate\n", publicKeyBytes[i])
		} else if i < 38 {
			fmt.Printf(" %02x", publicKeyBytes[i])
		}
	}
	fmt.Println()

	fmt.Println("WHY THIS FORMAT?")
	fmt.Println("  ✓ Standardized: Defined in SEC 1 (Standards for Efficient Cryptography)")
	fmt.Println("  ✓ Complete: Contains all information needed (both X and Y)")
	fmt.Println("  ✓ Compatible: Works with all cryptographic libraries")
	fmt.Println("  ✓ Clear: The 0x04 prefix makes the format unambiguous")
	fmt.Println()

	fmt.Println("WHAT HAPPENS NEXT?")
	fmt.Println("  When creating an Ethereum address:")
	fmt.Println("  1. Remove 0x04 prefix → Keep only X and Y (64 bytes)")
	fmt.Println("  2. Hash with Keccak-256 → Get 32-byte hash")
	fmt.Println("  3. Take last 20 bytes → Ethereum address")
	fmt.Println()

	fmt.Println("===============================================")
	fmt.Println()
}

// ExplainKeysAndChainPurpose provides a comprehensive explanation of
// Private Key, Public Key, and Chain ID purposes
func ExplainKeysAndChainPurpose(privateKey *ecdsa.PrivateKey) {
	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Println("UNDERSTANDING: Private Key, Public Key, and Chain ID")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println()

	// 1. Private Key
	fmt.Println("1. PRIVATE KEY (SECRET - Never Share!)")
	fmt.Println(strings.Repeat("-", 70))
	privateKeyBytes := crypto.FromECDSA(privateKey)
	fmt.Printf("   Your Private Key: 0x%x\n", privateKeyBytes)
	fmt.Println()
	fmt.Println("   PURPOSE:")
	fmt.Println("   ✓ Sign transactions - Creates cryptographic signature")
	fmt.Println("   ✓ Prove ownership - Proves you control the account")
	fmt.Println("   ✓ Authorize actions - Allows spending funds, calling contracts")
	fmt.Println()
	fmt.Println("   CHARACTERISTICS:")
	fmt.Println("   • Size: 32 bytes (256 bits)")
	fmt.Println("   • Secret: Must be kept private")
	fmt.Println("   • Unique: Each key is unique")
	fmt.Println("   • One-way: Can derive public key, but not reverse")
	fmt.Println()
	fmt.Println("   SECURITY:")
	fmt.Println("   ⚠️  If stolen: Attacker controls your account")
	fmt.Println("   ⚠️  If lost: You lose access forever")
	fmt.Println("   ✅ Store securely: Hardware wallet, encrypted file")
	fmt.Println()

	// 2. Public Key
	fmt.Println("2. PUBLIC KEY (Can Share Publicly)")
	fmt.Println(strings.Repeat("-", 70))
	publicKey := privateKey.Public()
	publicKeyECDSA, _ := publicKey.(*ecdsa.PublicKey)
	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)
	fmt.Printf("   Your Public Key: 0x%x\n", publicKeyBytes)
	fmt.Println()
	fmt.Println("   PURPOSE:")
	fmt.Println("   ✓ Verify signatures - Confirms transaction was signed by private key")
	fmt.Println("   ✓ Generate address - Ethereum address is derived from public key")
	fmt.Println("   ✓ Identity - Represents your account identity")
	fmt.Println()
	fmt.Println("   CHARACTERISTICS:")
	fmt.Println("   • Size: 65 bytes (0x04 + X coordinate + Y coordinate)")
	fmt.Println("   • Public: Safe to share with anyone")
	fmt.Println("   • Derived: Calculated from private key using ECDSA")
	fmt.Println("   • Cannot spend: Public key alone cannot spend funds")
	fmt.Println()
	fmt.Println("   RELATIONSHIP:")
	fmt.Println("   Private Key → [ECDSA] → Public Key → [Keccak-256] → Address")
	fmt.Println()

	// 3. Address
	address := GetAddressFromPrivateKey(privateKey)
	fmt.Println("3. ETHEREUM ADDRESS (Derived from Public Key)")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Printf("   Your Address: %s\n", address.Hex())
	fmt.Println()
	fmt.Println("   PURPOSE:")
	fmt.Println("   ✓ Receive funds - Others send ETH to this address")
	fmt.Println("   ✓ Identify account - Unique identifier on blockchain")
	fmt.Println("   ✓ Public identifier - Safe to share")
	fmt.Println()
	fmt.Println("   CHARACTERISTICS:")
	fmt.Println("   • Size: 20 bytes (40 hex characters)")
	fmt.Println("   • Format: 0x + 40 hex characters")
	fmt.Println("   • Derived: From public key via Keccak-256 hash")
	fmt.Println()

	// 4. Chain ID
	fmt.Println("4. CHAIN ID (Network Identifier)")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("   Common Chain IDs:")
	fmt.Println("   • Mainnet:  1        (Real ETH, real value)")
	fmt.Println("   • Sepolia:  11155111 (Testnet, free test ETH)")
	fmt.Println("   • Goerli:   5        (Testnet, free test ETH)")
	fmt.Println("   • Holesky:  17000    (Testnet, free test ETH)")
	fmt.Println()
	fmt.Println("   PURPOSE:")
	fmt.Println("   ✓ Network identification - Identifies which blockchain")
	fmt.Println("   ✓ Prevent replay attacks - Transaction from one network")
	fmt.Println("     cannot be replayed on another network")
	fmt.Println("   ✓ Transaction signing - Included in signature (EIP-155)")
	fmt.Println("   ✓ Wallet protection - Prevents sending to wrong network")
	fmt.Println()
	fmt.Println("   HOW IT WORKS:")
	fmt.Println("   When you sign a transaction:")
	fmt.Println("   Transaction + Chain ID → [Sign with Private Key] → Signed TX")
	fmt.Println()
	fmt.Println("   This means:")
	fmt.Println("   • Mainnet transaction (Chain ID 1) cannot be used on Sepolia")
	fmt.Println("   • Sepolia transaction (Chain ID 11155111) cannot be used on Mainnet")
	fmt.Println("   • Each network has isolated transaction space")
	fmt.Println()

	// Summary
	fmt.Println("SUMMARY: How They Work Together")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println()
	fmt.Println("When sending a transaction:")
	fmt.Println()
	fmt.Println("  1. You have: Private Key (secret)")
	fmt.Println("  2. Derived from it: Public Key (public)")
	fmt.Println("  3. Derived from public key: Address (public)")
	fmt.Println("  4. Network provides: Chain ID (public)")
	fmt.Println()
	fmt.Println("Transaction Flow:")
	fmt.Println("  ┌─────────────────────────────────────────────┐")
	fmt.Println("  │ 1. Create Transaction                        │")
	fmt.Println("  │    - From: Your Address                     │")
	fmt.Println("  │    - To: Recipient Address                  │")
	fmt.Println("  │    - Amount: ETH to send                    │")
	fmt.Println("  │    - Chain ID: Network identifier           │")
	fmt.Println("  └─────────────────┬───────────────────────────┘")
	fmt.Println("                    │")
	fmt.Println("                    ↓")
	fmt.Println("  ┌─────────────────────────────────────────────┐")
	fmt.Println("  │ 2. Sign Transaction                         │")
	fmt.Println("  │    - Use: Private Key (secret)             │")
	fmt.Println("  │    - Include: Chain ID in signature         │")
	fmt.Println("  │    - Result: Cryptographic signature        │")
	fmt.Println("  └─────────────────┬───────────────────────────┘")
	fmt.Println("                    │")
	fmt.Println("                    ↓")
	fmt.Println("  ┌─────────────────────────────────────────────┐")
	fmt.Println("  │ 3. Broadcast Transaction                    │")
	fmt.Println("  │    - Network verifies using: Public Key      │")
	fmt.Println("  │    - Checks: Chain ID matches network        │")
	fmt.Println("  │    - If valid: Transaction included in block │")
	fmt.Println("  └─────────────────────────────────────────────┘")
	fmt.Println()
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println()
}

// GetAddressFromPrivateKeyDetailed demonstrates the address generation process step by step
// This function shows intermediate values for educational purposes
func GetAddressFromPrivateKeyDetailed(privateKey *ecdsa.PrivateKey) {
	fmt.Println("\n=== Address Generation Process (Step by Step) ===")

	// Step 1: Show private key
	privateKeyBytes := crypto.FromECDSA(privateKey)
	fmt.Printf("Step 1 - Private Key: 0x%x (%d bytes)\n", privateKeyBytes, len(privateKeyBytes))

	// Step 2: Get public key
	publicKey := privateKey.Public()
	publicKeyECDSA, _ := publicKey.(*ecdsa.PublicKey)

	// Step 3: Convert to bytes
	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)
	fmt.Printf("Step 2 - Public Key (uncompressed): 0x%x (%d bytes)\n", publicKeyBytes, len(publicKeyBytes))
	fmt.Printf("         Format: [0x04 prefix] + [X: 32 bytes] + [Y: 32 bytes]\n")
	fmt.Printf("         First byte (format): 0x%02x\n", publicKeyBytes[0])
	fmt.Printf("         X coordinate: 0x%x\n", publicKeyBytes[1:33])
	fmt.Printf("         Y coordinate: 0x%x\n", publicKeyBytes[33:65])

	// Step 4: Remove prefix and hash
	xyCoordinates := publicKeyBytes[1:] // Remove 0x04 prefix
	fmt.Printf("Step 3 - X + Y coordinates (no prefix): 0x%x (%d bytes)\n", xyCoordinates, len(xyCoordinates))

	// Step 5: Hash with Keccak-256
	hash := sha3.NewLegacyKeccak256()
	hash.Write(xyCoordinates)
	hashResult := hash.Sum(nil)
	fmt.Printf("Step 4 - Keccak-256 hash: 0x%x (%d bytes)\n", hashResult, len(hashResult))

	// Step 6: Take last 20 bytes
	addressBytes := hashResult[12:]
	fmt.Printf("Step 5 - Last 20 bytes: 0x%x (%d bytes)\n", addressBytes, len(addressBytes))

	// Step 7: Final address
	address := common.BytesToAddress(addressBytes)
	fmt.Printf("Step 6 - Final Ethereum Address: %s\n", address.Hex())
	fmt.Println("===============================================")
	fmt.Println()
}

// SendTransaction sends an Ethereum transaction
//
// IMPORTANT: You CANNOT sign transactions with only Public Key + Chain Code!
// You MUST have the PRIVATE KEY to sign transactions.
//
// What Public Key + Chain Code CAN do:
//
//	✅ Derive child public keys
//	✅ Generate addresses
//	✅ Verify signatures (check if signature is valid)
//	✅ Create watch-only wallets
//	❌ CANNOT sign transactions (need private key!)
//	❌ CANNOT spend funds (need private key!)
//
// This function demonstrates how Private Key, Public Key, and Chain ID work together:
//
// 1. PRIVATE KEY (secret) - REQUIRED FOR SIGNING:
//   - Used to sign the transaction cryptographically
//   - Proves you own the account and authorize the transaction
//   - Never shared, kept secret
//   - WITHOUT THIS, YOU CANNOT SIGN!
//
// 2. PUBLIC KEY (derived from private key):
//   - Used to verify the signature is valid (after signing)
//   - Derived from private key using ECDSA
//   - Can be shared publicly (safe)
//   - CANNOT be used to sign transactions
//
// 3. CHAIN ID (network identifier):
//   - Identifies which blockchain network (Mainnet, Sepolia, etc.)
//   - Included in transaction signature (EIP-155)
//   - Prevents replay attacks (transaction from one network can't be used on another)
//   - Examples: Mainnet=1, Sepolia=11155111, Goerli=5
//
// The signing process:
//
//	Transaction + Chain ID → [Sign with Private Key] → Signed Transaction
//	The signature can be verified using the Public Key
//
// See PUBLIC_KEY_SIGNING_EXPLAINED.md for detailed explanation
func SendTransaction(
	client *ethclient.Client,
	privateKey *ecdsa.PrivateKey,
	toAddress common.Address,
	amount *big.Int,
	gasLimit uint64,
	gasPrice *big.Int,
	data []byte,
) (*types.Transaction, error) {
	// Get the address from private key
	// Address is derived from: Private Key → Public Key → Address
	fromAddress := GetAddressFromPrivateKey(privateKey)

	// Get nonce
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get nonce: %v", err)
	}

	// Get chain ID from the network
	// Chain ID identifies which blockchain network we're using
	// This is included in the signature to prevent replay attacks
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %v", err)
	}

	// Create transaction
	tx := types.NewTransaction(
		nonce,
		toAddress,
		amount,
		gasLimit,
		gasPrice,
		data,
	)

	// Sign transaction with private key and chain ID
	// EIP-155 signer includes chain ID in the signature
	// This ensures the transaction is only valid on the specified network
	// Private key is used to create the cryptographic signature
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %v", err)
	}

	// Send transaction
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		return nil, fmt.Errorf("failed to send transaction: %v", err)
	}

	return signedTx, nil
}

// GetExplorerURL returns the blockchain explorer URL based on chain ID
func GetExplorerURL(chainID *big.Int, txHash common.Hash) string {
	chainIDInt := chainID.Int64()
	switch chainIDInt {
	case 1: // Mainnet
		return fmt.Sprintf("https://etherscan.io/tx/%s", txHash.Hex())
	case 11155111: // Sepolia
		return fmt.Sprintf("https://sepolia.etherscan.io/tx/%s", txHash.Hex())
	case 5: // Goerli
		return fmt.Sprintf("https://goerli.etherscan.io/tx/%s", txHash.Hex())
	case 17000: // Holesky
		return fmt.Sprintf("https://holesky.etherscan.io/tx/%s", txHash.Hex())
	default:
		return fmt.Sprintf("https://etherscan.io/tx/%s", txHash.Hex())
	}
}

// GetTestnetRPC returns a testnet RPC URL based on network name
func GetTestnetRPC(network string) string {
	switch network {
	case "sepolia":
		return "https://rpc.sepolia.org"
	case "goerli":
		return "https://rpc.ankr.com/eth_goerli"
	case "holesky":
		return "https://rpc.holesky.ethpandaops.io"
	default:
		return "https://rpc.sepolia.org" // Default to Sepolia
	}
}

func main() {
	// Load .env file if it exists (ignore error if file doesn't exist)
	_ = godotenv.Load()

	// Configuration - you can modify these values
	mnemonic := os.Getenv("MNEMONIC")
	if mnemonic == "" {
		// Example mnemonic - NEVER use this in production!
		// In production, use environment variable or secure input

		panic("PANIC: Set MNEMONIC environment variable for production use.")
	}

	// Network selection (testnet by default)
	network := os.Getenv("NETWORK")
	if network == "" {
		network = "sepolia" // Default to Sepolia testnet
		log.Println("Using Sepolia testnet. Set NETWORK environment variable (sepolia/goerli/holesky/mainnet) to change.")
	}

	// RPC endpoint - use your own Ethereum node or public RPC
	rpcURL := os.Getenv("RPC_URL")
	if rpcURL == "" {
		// Use testnet RPC by default
		if network == "mainnet" {
			rpcURL = "https://eth.llamarpc.com"
		} else {
			rpcURL = GetTestnetRPC(network)
		}
		log.Printf("Using %s RPC URL: %s", network, rpcURL)
		log.Println("Set RPC_URL environment variable to use your own node.")
	}

	// Recipient address
	toAddressStr := os.Getenv("TO_ADDRESS")
	if toAddressStr == "" {
		log.Fatal("TO_ADDRESS environment variable is required")
	}
	toAddress := common.HexToAddress(toAddressStr)

	// Amount to send (in wei)
	amountStr := os.Getenv("AMOUNT")
	if amountStr == "" {
		amountStr = "1000000000000000" // 0.001 ETH
		log.Println("Using default amount: 0.001 ETH")
	}
	amount, ok := new(big.Int).SetString(amountStr, 10)
	if !ok {
		log.Fatal("Invalid amount format")
	}

	// Account index (default: 0)
	accountIndex := uint32(0)

	fmt.Println("=== Ethereum Transaction Sender ===")
	fmt.Printf("Network: %s\n", network)
	fmt.Printf("RPC URL: %s\n", rpcURL)
	fmt.Printf("Account Index: %d\n", accountIndex)
	fmt.Println()

	// Step 1: Derive private key from seed phrase
	fmt.Println("Step 1: Deriving private key from seed phrase...")
	privateKey, err := DerivePrivateKeyFromSeed(strings.TrimSpace(mnemonic), accountIndex)
	if err != nil {
		log.Fatalf("Failed to derive private key: %v", err)
	}

	// Get address
	address := GetAddressFromPrivateKey(privateKey)
	fmt.Printf("Derived Address: %s\n", address.Hex())
	fmt.Printf("Private Key: 0x%x\n", crypto.FromECDSA(privateKey))

	// Show detailed explanations (optional - for educational purposes)
	// Uncomment the lines below to see detailed explanations:
	// ExplainKeysAndChainPurpose(privateKey)    // Explains Private Key, Public Key, Chain ID
	// ExplainPublicKeyFormat(privateKey)        // Explains 0x04 + X + Y format
	// GetAddressFromPrivateKeyDetailed(privateKey)  // Shows step-by-step address generation

	fmt.Println()

	// Step 2: Connect to Ethereum client
	fmt.Println("Step 2: Connecting to Ethereum client...")
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatalf("Failed to connect to Ethereum client: %v", err)
	}
	defer client.Close()

	// Get chain ID
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatalf("Failed to get chain ID: %v", err)
	}
	fmt.Printf("Chain ID: %s\n", chainID.String())

	// Get balance
	balance, err := client.BalanceAt(context.Background(), address, nil)
	if err != nil {
		log.Fatalf("Failed to get balance: %v", err)
	}
	fmt.Printf("Balance: %s ETH\n", new(big.Float).Quo(new(big.Float).SetInt(balance), big.NewFloat(1e18)).Text('f', 6))
	fmt.Println()

	// Step 3: Get gas price
	fmt.Println("Step 3: Getting current gas price...")
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatalf("Failed to get gas price: %v", err)
	}
	fmt.Printf("Gas Price: %s wei\n", gasPrice.String())
	fmt.Println()

	// Step 4: Estimate gas limit
	fmt.Println("Step 4: Estimating gas limit...")
	msg := ethereum.CallMsg{
		From:  address,
		To:    &toAddress,
		Value: amount,
	}
	gasLimit, err := client.EstimateGas(context.Background(), msg)
	if err != nil {
		log.Printf("Failed to estimate gas, using default: %v", err)
		gasLimit = 21000 // Standard ETH transfer gas limit
	}
	fmt.Printf("Gas Limit: %d\n", gasLimit)
	fmt.Println()

	// Step 5: Send transaction
	fmt.Println("Step 5: Creating and sending transaction...")
	fmt.Printf("To: %s\n", toAddress.Hex())
	fmt.Printf("Amount: %s ETH\n", new(big.Float).Quo(new(big.Float).SetInt(amount), big.NewFloat(1e18)).Text('f', 6))
	fmt.Println()

	tx, err := SendTransaction(
		client,
		privateKey,
		toAddress,
		amount,
		gasLimit,
		gasPrice,
		nil, // No data for simple ETH transfer
	)
	if err != nil {
		log.Fatalf("Failed to send transaction: %v", err)
	}

	fmt.Printf("Transaction Hash: %s\n", tx.Hash().Hex())
	fmt.Println()

	// Step 6: Wait for transaction receipt
	fmt.Println("Step 6: Waiting for transaction confirmation...")
	receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
	if err != nil {
		log.Printf("Transaction sent but receipt not available yet: %v", err)
		explorerURL := GetExplorerURL(chainID, tx.Hash())
		log.Printf("You can check the transaction at: %s", explorerURL)
		return
	}

	fmt.Printf("Transaction confirmed in block: %d\n", receipt.BlockNumber.Uint64())
	fmt.Printf("Gas Used: %d\n", receipt.GasUsed)
	fmt.Printf("Status: %s\n", func() string {
		if receipt.Status == 1 {
			return "Success"
		}
		return "Failed"
	}())
	explorerURL := GetExplorerURL(chainID, tx.Hash())
	fmt.Printf("View on Explorer: %s\n", explorerURL)
}
