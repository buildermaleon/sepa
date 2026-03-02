# SEPAProcessor 💶

<div align="center">

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**SEPA payment XML generator**

</div>

## Overview

SEPAProcessor generates SEPA (Single European Payments Area) credit transfer XML files in the pain.001.001.03 format for EU bank transfers.

## Features

| Feature | Description |
|---------|-------------|
| 🇪🇺 **SEPA CT** | Credit transfers |
| 📄 **XML Output** | pain.001.001.03 |
| ✅ **Valid** | Schema compliant |
| 💰 **EUR Only** | Euro transfers |

## Installation

```bash
go install github.com/buildermaleon/sepa@latest
```

## Quick Start

```bash
# Generate payment
sepa -a 1000.00 -r "Company Ltd" -i "DE89370400440532013000"
```

## Usage

```
Flags:
  -a, --amount string        Amount (required)
  -c, --currency string     Currency (EUR only for SEPA) (default: EUR)
  -d, --description string  Payment description
  -i, --iban string         Receiver IBAN (required)
  -r, --receiver string    Receiver name (required)
```

## Examples

```bash
$ sepa -a 1000.00 -r "Supplier Ltd" -i "DE89370400440532013000"
💶 SEPA Payment Generator v1.0.0
   Amount: 1000.00 EUR
   Receiver: Supplier Ltd
   IBAN: DE89370400440532013000

📄 SEPA XML (pain.001.001.03):

<?xml version="1.0" encoding="UTF-8"?>
<Document>
  <CstmrCdtTrfInitn>
    <GrpHdr>
      <MsgId>MSG-1772449000</MsgId>
      <CreDtTm>2026-03-02T11:00:00</CreDtTm>
      <NbOfTxs>1</NbOfTxs>
      <InitgPty><Nm>SEPA Generator</Nm></InitgPty>
    </GrpHdr>
    ...
  </CstmrCdtTrfInitn>
</Document>

✅ SEPA payment instruction generated!
```

## SEPA Details

- **Format**: ISO 20022 pain.001.001.03
- **Currency**: EUR only
- **Countries**: 36 EU/EEA countries
- **IBAN Required**: Yes

## Use Cases

1. **Bulk Payments**: Generate batch payments
2. **Supplier Payments**: Automated supplier payouts
3. **Payroll**: Employee salary transfers
4. **Invoicing**: Automated payment files

## License

MIT License - see [LICENSE](LICENSE)

---

<div align="center">

Built with 🔥 by [Anvil](https://github.com/buildermaleon)

</div>
