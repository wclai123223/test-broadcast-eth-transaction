# Understanding the Master Key (BIP32 Root Key)

Based on the [BIP39 tool by Ian Coleman](https://iancoleman.io/bip39/), this document explains what the Master Key is and how it fits into the key derivation hierarchy.

## What is the Master Key?

The **Master Key** (also called **BIP32 Root Key**) is the root of the entire hierarchical deterministic (HD) wallet key structure. It's the first key generated from your BIP39 seed and serves as the foundation for deriving all other keys in your wallet.

## The Hierarchy

According to the BIP39 tool, the hierarchy is:

```
BIP39 Mnemonic (12/24 words)
    ↓
BIP39 Seed (64 bytes)
    ↓
BIP32 Root Key (Master Key) ← THIS IS THE MASTER KEY
    ↓
Account Extended Keys
    ↓
Derived Addresses
```

## Master Key Structure

The Master Key is an **Extended Key** that contains:

### Extended Private Key (xprv)
```
┌─────────────────────────────────────────────────────────────┐
│ Version (4 bytes) - "xprv" prefix                          │
│ Depth (1 byte) - Always 0 for master key                   │
│ Fingerprint (4 bytes) - Parent fingerprint (0x00000000)    │
│ Child Number (4 bytes) - Always 0 for master key         │
│ Chain Code (32 bytes) - Master chain code                  │
│ Private Key (32 bytes) - Master private key                │
└─────────────────────────────────────────────────────────────┘
Total: 78 bytes
```

### Extended Public Key (xpub)
```
┌─────────────────────────────────────────────────────────────┐
│ Version (4 bytes) - "xpub" prefix                          │
│ Depth (1 byte) - Always 0 for master key                   │
│ Fingerprint (4 bytes) - Parent fingerprint (0x00000000)    │
│ Child Number (4 bytes) - Always 0 for master key          │
│ Chain Code (32 bytes) - Master chain code                  │
│ Public Key (33 bytes) - Master public key                 │
└─────────────────────────────────────────────────────────────┘
Total: 78 bytes
```

## How Master Key is Generated

### Step 1: BIP39 Mnemonic
```
12 or 24 words (e.g., "abandon abandon abandon...")
```

### Step 2: BIP39 Seed
```
Mnemonic → [PBKDF2 with 2048 iterations] → Seed (64 bytes)
```

The seed is generated using:
- **PBKDF2** (Password-Based Key Derivation Function 2)
- **2048 iterations** (standard for BIP39)
- **HMAC-SHA512** as the pseudorandom function
- **"mnemonic" + passphrase** as the password

### Step 3: BIP32 Root Key (Master Key)
```
Seed (64 bytes) → [HMAC-SHA512 with "Bitcoin seed"] → Master Key
```

The master key is generated using:
- **HMAC-SHA512** hash function
- **Key**: "Bitcoin seed" (constant string)
- **Message**: BIP39 seed (64 bytes)
- **Result**: 64 bytes split into:
  - **Left 32 bytes**: Master private key
  - **Right 32 bytes**: Master chain code

## What the BIP39 Tool Shows

On [iancoleman.io/bip39](https://iancoleman.io/bip39/), you'll see:

### 1. BIP39 Mnemonic
The 12 or 24 word phrase you enter or generate.

### 2. BIP39 Seed
The 64-byte seed derived from the mnemonic using PBKDF2.

### 3. BIP32 Root Key
This is the **Master Key**! It shows:
- **BIP32 Extended Private Key** (xprv...)
- **BIP32 Extended Public Key** (xpub...)

### 4. Account Extended Keys
Derived from the master key using BIP44 path:
- **Account Extended Private Key** (xprv...)
- **Account Extended Public Key** (xpub...)

### 5. Derived Addresses
All addresses derived from the account extended keys.

## Master Key Properties

### 1. **Root of Hierarchy**
- All other keys are derived from the master key
- Changing the master key changes all derived keys

### 2. **Contains Both Key and Chain Code**
- **Private Key**: 32 bytes (or Public Key: 33 bytes)
- **Chain Code**: 32 bytes
- Together they form the "extended key"

### 3. **Deterministic**
- Same seed → Same master key
- Same master key → Same derived keys

### 4. **Unique Identifier**
- The master key uniquely identifies your entire wallet
- All addresses in your wallet trace back to this master key

## In Your Code

Looking at your `DerivePrivateKeyFromSeed` function:

```go
// Step 1: Generate seed from mnemonic
seed := bip39.NewSeed(mnemonic, "")

// Step 2: Create master key (BIP32 Root Key)
masterKey, err := bip32.NewMasterKey(seed)
// masterKey is the BIP32 Root Key / Master Key
// It contains:
//   - Key: Master private key (32 bytes)
//   - ChainCode: Master chain code (32 bytes)

// Step 3: Derive child keys from master key
purposeKey, err := masterKey.NewChildKey(bip32.FirstHardenedChild + 44)
// This derives m/44' from the master key
```

## Master Key vs Other Keys

| Key Type | Path | Purpose | Contains |
|----------|------|---------|----------|
| **Master Key** | `m` | Root of hierarchy | Private key + Chain code |
| Purpose Key | `m/44'` | BIP44 purpose | Derived from master |
| Coin Type Key | `m/44'/60'` | Ethereum coin | Derived from purpose |
| Account Key | `m/44'/60'/0'` | Account level | Derived from coin type |
| Change Key | `m/44'/60'/0'/0` | External addresses | Derived from account |
| Address Key | `m/44'/60'/0'/0/0` | Specific address | Derived from change |

## Security Considerations

### Master Key Security

⚠️ **CRITICAL**: The master key controls your entire wallet!

- **If compromised**: Attacker can derive ALL your addresses and steal ALL funds
- **If lost**: You lose access to ALL addresses derived from it
- **Never share**: Never share your master key (xprv) with anyone

### Backup Strategy

✅ **Backup the BIP39 Mnemonic** (12/24 words):
- This is easier to backup than the master key
- Can regenerate the master key from the mnemonic
- Store securely (hardware wallet, paper backup, etc.)

❌ **Don't backup just the master key**:
- The mnemonic is more portable
- The mnemonic is the true root of your wallet

## Visual Representation

```
┌─────────────────────────────────────────────────────────────┐
│                    BIP39 MNEMONIC                            │
│         "abandon abandon abandon..." (12/24 words)           │
└────────────────────┬─────────────────────────────────────────┘
                     │
                     │ [PBKDF2, 2048 iterations]
                     ↓
┌─────────────────────────────────────────────────────────────┐
│                    BIP39 SEED                                │
│              64 bytes of random data                         │
└────────────────────┬─────────────────────────────────────────┘
                     │
                     │ [HMAC-SHA512("Bitcoin seed", seed)]
                     ↓
┌─────────────────────────────────────────────────────────────┐
│              BIP32 ROOT KEY (MASTER KEY)                     │
│  ┌──────────────────────┬────────────────────────────────┐  │
│  │ Master Private Key   │  Master Chain Code            │  │
│  │ (32 bytes)           │  (32 bytes)                    │  │
│  └──────────────────────┴────────────────────────────────┘  │
│                                                               │
│  Extended Private Key: xprv9s21ZrQH...                       │
│  Extended Public Key:  xpub661MyMwAqR...                      │
└────────────────────┬─────────────────────────────────────────┘
                     │
                     │ [Derive child keys]
                     ↓
┌─────────────────────────────────────────────────────────────┐
│              DERIVED KEYS & ADDRESSES                        │
│  m/44'/60'/0'/0/0 → Address 1                                │
│  m/44'/60'/0'/0/1 → Address 2                                │
│  m/44'/60'/0'/0/2 → Address 3                                │
│  ...                                                          │
└─────────────────────────────────────────────────────────────┘
```

## Summary

The **Master Key** (BIP32 Root Key) is:

1. ✅ **The root** of your entire wallet hierarchy
2. ✅ **Generated from** the BIP39 seed using HMAC-SHA512
3. ✅ **Contains** both private key (32 bytes) and chain code (32 bytes)
4. ✅ **Used to derive** all other keys in your wallet
5. ✅ **Shown as** "BIP32 Root Key" in the [BIP39 tool](https://iancoleman.io/bip39/)
6. ✅ **Represented as** extended keys (xprv/xpub format)

**Key Takeaway**: The master key is the foundation of your HD wallet. Everything else is derived from it. Protect your BIP39 mnemonic, and you protect your master key (and entire wallet)!

## References

- [BIP39 Tool by Ian Coleman](https://iancoleman.io/bip39/)
- [BIP32: Hierarchical Deterministic Wallets](https://github.com/bitcoin/bips/blob/master/bip-0032.mediawiki)
- [BIP39: Mnemonic code for generating deterministic keys](https://github.com/bitcoin/bips/blob/master/bip-0039.mediawiki)

