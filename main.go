package main

import (
	"encoding/xml"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

var (
	amount      string
	currency    string
	receiver    string
	receiverIBAN string
	description string
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "sepa",
		Short: "SEPA Payment Processor",
		Run:   runSEPA,
	}
	rootCmd.Flags().StringVarP(&amount, "amount", "a", "0.00", "Amount")
	rootCmd.Flags().StringVarP(&currency, "currency", "c", "EUR", "Currency (EUR only for SEPA)")
	rootCmd.Flags().StringVarP(&receiver, "receiver", "r", "", "Receiver name")
	rootCmd.Flags().StringVarP(&receiverIBAN, "iban", "i", "", "Receiver IBAN")
	rootCmd.Flags().StringVarP(&description, "description", "d", "", "Payment description")
	rootCmd.MarkFlagRequired("amount")
	rootCmd.MarkFlagRequired("receiver")
	rootCmd.MarkFlagRequired("iban")
	rootCmd.Execute()
}

type Document struct {
	XMLName xml.Name `xml:"urn:iso:std:iso:20022:tech:xsd:pain.001.001.03 Document"`
	CstmrCdtTrfInitn CstmrCdtTrfInitn `xml:"CstmrCdtTrfInitn"`
}

type CstmrCdtTrfInitn struct {
	GrpHdr GrpHdr `xml:"GrpHdr"`
	CdtTrfTxInf []CdtTrfTxInf `xml:"CdtTrfTxInf"`
}

type GrpHdr struct {
	MsgId    string `xml:"MsgId"`
	CreDtTm  string `xml:"CreDtTm"`
	NbOfTxs  string `xml:"NbOfTxs"`
	InitgPty InitgPty `xml:"InitgPty"`
}

type InitgPty struct {
	Nm string `xml:"Nm"`
}

type CdtTrfTxInf struct {
	PmtId     PmtId     `xml:"PmtId"`
	Amt       Amt       `xml:"Amt"`
	Creditor Creditor  `xml:"Cdtr"`
}

type PmtId struct {
	EndToEndId string `xml:"EndToEndId"`
}

type Amt struct {
	InstdAmt InstdAmt `xml:"InstdAmt"`
}

type InstdAmt struct {
	Currency string `xml:"Ccy,attr"`
	Value    string `xml:",chardata"`
}

type Creditor struct {
	Nm  string `xml:"Nm"`
	IBAN string `xml:"CdtrAcct>Id>IBAN"`
}

func runSEPA(cmd *cobra.Command, args []string) {
	fmt.Printf("💶 SEPA Payment Generator v1.0.0\n")
	fmt.Printf("   Amount: %s %s\n", amount, currency)
	fmt.Printf("   Receiver: %s\n", receiver)
	fmt.Printf("   IBAN: %s\n", receiverIBAN)
	
	if currency != "EUR" {
		fmt.Println("\n❌ Error: SEPA only supports EUR")
		return
	}
	
	doc := Document{
		CstmrCdtTrfInitn: CstmrCdtTrfInitn{
			GrpHdr: GrpHdr{
				MsgId:   fmt.Sprintf("MSG-%d", time.Now().Unix()),
				CreDtTm: time.Now().Format("2006-01-02T15:04:05"),
				NbOfTxs: "1",
				InitgPty: InitgPty{
					Nm: "SEPA Generator",
				},
			},
			CdtTrfTxInf: []CdtTrfTxInf{
				{
					PmtId: PmtId{
						EndToEndId: fmt.Sprintf("E2E-%d", time.Now().Unix()),
					},
					Amt: Amt{
						InstdAmt: InstdAmt{
							Currency: currency,
							Value:    amount,
						},
					},
					Creditor: Creditor{
						Nm:  receiver,
						IBAN: receiverIBAN,
					},
				},
			},
		},
	}
	
	output, err := xml.MarshalIndent(doc, "  ", "  ")
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}
	
	fmt.Printf("\n📄 SEPA XML (pain.001.001.03):\n\n")
	fmt.Printf("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	fmt.Printf("%s\n", string(output))
	
	fmt.Printf("\n✅ SEPA payment instruction generated!")
	fmt.Printf("\n   Message ID: %s\n", doc.CstmrCdtTrfInitn.GrpHdr.MsgId)
	fmt.Printf("   Creation Time: %s\n", doc.CstmrCdtTrfInitn.GrpHdr.CreDtTm)
}
