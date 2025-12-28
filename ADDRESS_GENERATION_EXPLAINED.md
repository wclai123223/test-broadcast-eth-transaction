# How Ethereum Address Generation Works

This document explains in detail how an Ethereum address is generated from a private key, step by step.

## Overview

An Ethereum address is a 20-byte identifier (40 hex characters) that uniquely identifies an account on the Ethereum blockchain. It's derived from a private key through a deterministic process.

## The Complete Process

### Step 1: Start with a Private Key

```
Private Key: 64 hex characters (256 bits)
Example: 0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef
```

- This is your **secret** - never share it!
- It's a random 256-bit number
- Used to sign transactions

### Step 2: Derive the Public Key

Using **Elliptic Curve Digital Signature Algorithm (ECDSA)** with the **secp256k1** curve:

```
Private Key → Public Key (via ECDSA)
```

The public key is a point on an elliptic curve, represented as:
- **X coordinate**: 32 bytes
- **Y coordinate**: 32 bytes

**Uncompressed Format**: `0x04 + X (32 bytes) + Y (32 bytes)` = **65 bytes total**

```
Public Key (uncompressed): 
0x04 + [X coordinate: 32 bytes] + [Y coordinate: 32 bytes]
```

Example structure:
```
0x04a1b2c3d4e5f6... (X coordinate) ...x9y8z7w6v5u4... (Y coordinate)
```

### Step 3: Remove the Format Prefix

Remove the first byte (`0x04`) which indicates uncompressed format:

```
Before: 0x04 + X (32 bytes) + Y (32 bytes) = 65 bytes
After:  X (32 bytes) + Y (32 bytes) = 64 bytes
```

We only need the X and Y coordinates for hashing.

### Step 4: Hash with Keccak-256

**Important**: Ethereum uses **Keccak-256**, NOT SHA-256!

- **Keccak-256** is part of the SHA-3 family
- It produces a **32-byte hash** (256 bits)
- It's a one-way function (cannot be reversed)

```
64 bytes (X + Y) → Keccak-256 → 32 bytes hash
```

### Step 5: Take the Last 20 Bytes

From the 32-byte hash, take the **rightmost 20 bytes** (bytes 12-31):

```
32-byte hash: [byte0, byte1, ..., byte11, byte12, byte13, ..., byte31]
                                    ↑___________________________↑
                                    Take these 20 bytes
```

This gives us the **20-byte Ethereum address**.

### Step 6: Format as Address

Add the `0x` prefix and convert to hexadecimal:

```
20 bytes → 40 hex characters → 0x + 40 hex = 42 characters total
```

**Final Ethereum Address**: `0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb`

## Visual Flow Diagram

```
Private Key (256 bits)
    ↓
[ECDSA Derivation]
    ↓
Public Key (65 bytes: 0x04 + X + Y)
    ↓
[Remove 0x04 prefix]
    ↓
X + Y coordinates (64 bytes)
    ↓
[Keccak-256 Hash]
    ↓
32-byte hash
    ↓
[Take last 20 bytes]
    ↓
Ethereum Address (20 bytes = 40 hex chars)
```

## Code Example Breakdown

```go
// 1. Get public key from private key
publicKey := privateKey.Public()

// 2. Convert to bytes (65 bytes: 0x04 + X + Y)
publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)
// Result: [0x04, X[0..31], Y[0..31]]

// 3. Hash with Keccak-256 (skip first byte 0x04)
hash := sha3.NewLegacyKeccak256()
hash.Write(publicKeyBytes[1:]) // Hash 64 bytes (X + Y)

// 4. Get 32-byte hash result
hashResult := hash.Sum(nil)

// 5. Take last 20 bytes
addressBytes := hashResult[12:] // bytes[12:32] = 20 bytes

// 6. Format as address
address := common.BytesToAddress(addressBytes)
```

## Key Points

1. **Deterministic**: Same private key always produces the same address
2. **One-way**: Cannot derive private key from address
3. **Cryptographically secure**: Uses proven cryptographic algorithms
4. **Compact**: 20 bytes is shorter than full public key (65 bytes)
5. **Unique**: Extremely low probability of address collision

## Why These Specific Steps?

### Why Keccak-256 instead of SHA-256?
- Ethereum was designed before SHA-3 was finalized
- Keccak-256 was chosen as Ethereum's hashing algorithm
- It's part of the SHA-3 family and is cryptographically secure

### Why take the last 20 bytes?
- 20 bytes provides 2^160 possible addresses (extremely large space)
- Reduces address size from 65 bytes (public key) to 20 bytes
- Still maintains uniqueness and security

### Why remove the 0x04 prefix?
- The 0x04 byte is just a format indicator
- It's not part of the actual key data
- We only need the X and Y coordinates for hashing

## Security Considerations

1. **Private Key Security**: 
   - Never share your private key
   - Never commit it to version control
   - Use secure storage methods

2. **Address Verification**:
   - Always verify addresses before sending transactions
   - One typo = lost funds (addresses are checksummed but typos can still be valid addresses)

3. **Deterministic Nature**:
   - Same seed phrase + derivation path = same address
   - This is why you can recover wallets with seed phrases

## Testing Your Understanding

Try to trace through this example:

```
Private Key: 0x0000000000000000000000000000000000000000000000000000000000000001
    ↓
Public Key: 0x04 + X + Y (65 bytes)
    ↓
Remove 0x04: X + Y (64 bytes)
    ↓
Keccak-256: 32-byte hash
    ↓
Last 20 bytes: Ethereum Address
```

The address for private key `0x0000...0001` is:
`0x7E5F4552091A69125d5DfCb7b8C2659029395Bdf`

## References

- [Ethereum Yellow Paper](https://ethereum.github.io/yellowpaper/paper.pdf)
- [ECDSA on secp256k1](https://en.bitcoin.it/wiki/Secp256k1)
- [Keccak-256](https://keccak.team/keccak.html)
- [BIP-32/44](https://github.com/bitcoin/bips/blob/master/bip-0044.mediawiki)

