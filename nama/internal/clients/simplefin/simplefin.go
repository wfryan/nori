package simplefin

import (
	"encoding/json"
)

type Org struct {
	Domain  string `json:"domain"`
	Name    string `json:"name"`
	SfinURL string `json:"sfin-url"`
	URL     string `json:"url"`
	ID      string `json:"id"`
}

type Transaction struct {
	ID           string `json:"id"`
	Posted       int64  `json:"posted"`
	Amount       string `json:"amount"`
	Description  string `json:"description"`
	Payee        string `json:"payee"`
	Memo         string `json:"memo"`
	TransactedAt int64  `json:"transacted_at"`
}

type Account struct {
	ID               string        `json:"id"`
	Name             string        `json:"name"`
	Currency         string        `json:"currency"`
	Balance          string        `json:"balance"`
	AvailableBalance string        `json:"available-balance"`
	BalanceDate      int64         `json:"balance-date"`
	Transactions     []Transaction `json:"transactions"`
}

type AccountsResponse struct {
	Accounts []Account `json:"accounts"`
}

func GetAccounts() (*AccountsResponse, error) {
	// url := "https://E8C2282F8D186377CC2C5148F4C5D6216D94E880159CB58729B87F48EE06FD43:6FAE8B3A72DE4A9A0B2C8DBB2E015F71E1F337F71DBE7E352611B547F899A9F1@beta-bridge.simplefin.org/simplefin"
	// res, err := http.Get(url + "/accounts?start-date=0")
	// if err != nil {
	// 	return nil, err
	// }
	//
	// defer res.Body.Close()
	//
	// bs, err := io.ReadAll(res.Body)
	// if err != nil {
	// 	return nil, err
	// }

	bs := []byte(d)
	accountsResponse := &AccountsResponse{}
	err := json.Unmarshal(bs, accountsResponse)
	if err != nil {
		return nil, err
	}

	return accountsResponse, nil
}

var d = `
{
    "errors": [
        "Connection to Apple Card (Updated Monthly)  may need attention. The answer or answers were not provided in time. Please try again.",
        "Requested date range exceeds limit of 365 days and was capped."
    ],
    "accounts": [
        {
            "org": {
                "domain": "www.chase.com",
                "name": "Chase Bank",
                "sfin-url": "https://beta-bridge.simplefin.org/simplefin",
                "url": "https://www.chase.com",
                "id": "www.chase.com"
            },
            "id": "ACT-f33a689e-6091-469e-9194-7a3a21dfb470",
            "name": "TOTAL CHECKING",
            "currency": "USD",
            "balance": "8086.00",
            "available-balance": "8086.00",
            "balance-date": 1761485558,
            "transactions": [
                {
                    "id": "TRN-0fb9a01e-74d4-4362-b6c0-68b93446d0b6",
                    "posted": 1761307200,
                    "amount": "2370.82",
                    "description": "PTC INC PAYROLL PPD ID: XXXXXX6152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1761307200
                },
                {
                    "id": "TRN-3e988a20-19f0-49f7-ac96-6b8428b1a809",
                    "posted": 1761307200,
                    "amount": "-38.06",
                    "description": "AMZ_STORECRD_PMT PAYMENT 604578119679945 WEB ID: 9130142001",
                    "payee": "Amazon Store Card",
                    "memo": "",
                    "transacted_at": 1761307200
                },
                {
                    "id": "TRN-b9ab6caf-538e-4ffe-a739-e7e1d85ebb9f",
                    "posted": 1761134400,
                    "amount": "-990.87",
                    "description": "CHASE CREDIT CRD AUTOPAY PPD ID: XXXXXX9224",
                    "payee": "Chase Credit Card",
                    "memo": "",
                    "transacted_at": 1761134400
                },
                {
                    "id": "TRN-b0aec791-606e-46c7-801b-430885d710b3",
                    "posted": 1761048000,
                    "amount": "-94.99",
                    "description": "VERIZON PAYMENTREC XXXXXXXXX0001 WEB ID: XXXXXX7101",
                    "payee": "Verizon",
                    "memo": "",
                    "transacted_at": 1761048000
                },
                {
                    "id": "TRN-a21d4191-b8c7-4fa2-87e8-f7b57d4b2f98",
                    "posted": 1760097600,
                    "amount": "-20.61",
                    "description": "NGRID06 NGRID06WEB XXXXXX4013 WEB ID: XXXXXX4002",
                    "payee": "National Grid",
                    "memo": "",
                    "transacted_at": 1760097600
                },
                {
                    "id": "TRN-ec0b14fc-45c8-47a9-9cf9-3a9dfdfa8552",
                    "posted": 1760097600,
                    "amount": "2305.46",
                    "description": "PTC INC PAYROLL PPD ID: XXXXXX6152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1760097600
                },
                {
                    "id": "TRN-c9b4fad0-1ead-43ac-bc25-7d2f500eceee",
                    "posted": 1759838400,
                    "amount": "3343.78",
                    "description": "VANGUARD SELL INVESTMENT PPD ID: VMC RED",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1759838400
                },
                {
                    "id": "TRN-9e2148c3-94f7-460b-8dac-1cc47d157615",
                    "posted": 1759492800,
                    "amount": "-3188.35",
                    "description": "MOUNTVERNON-FR37 WEB PMTS T8K4GK WEB ID: XXXXXX6709",
                    "payee": "Mountvernon Web T",
                    "memo": "",
                    "transacted_at": 1759492800
                },
                {
                    "id": "TRN-2e320010-75ee-4875-bcf9-9ecb7a488f18",
                    "posted": 1759406400,
                    "amount": "-52.20",
                    "description": "VENMO PAYMENT XXXXXXXXX4717 WEB ID: XXXXXX1992",
                    "payee": "Transfer to Venmo",
                    "memo": "",
                    "transacted_at": 1759406400
                },
                {
                    "id": "TRN-3d255068-46b2-42b6-bc6f-9435378a2848",
                    "posted": 1759147200,
                    "amount": "-42.45",
                    "description": "VENMO PAYMENT XXXXXXXXX7923 WEB ID: XXXXXX1992",
                    "payee": "Transfer to Venmo",
                    "memo": "",
                    "transacted_at": 1759147200
                },
                {
                    "id": "TRN-2ec58bb7-754e-479e-82a0-37ba5b8f5cd5",
                    "posted": 1759147200,
                    "amount": "-146.42",
                    "description": "EVERSOURCE WEB_PAY XXXXXXXXXX0825 WEB ID: XXXXXX2013",
                    "payee": "Eversource Energy",
                    "memo": "",
                    "transacted_at": 1758974400
                },
                {
                    "id": "TRN-33b15de1-59fa-4908-8b44-0ca7cd6b007f",
                    "posted": 1758888000,
                    "amount": "-15.00",
                    "description": "Arbella Ins debitpmt PPD ID: FXXXXX6791",
                    "payee": "Arbella Insurance Debitpmt",
                    "memo": "",
                    "transacted_at": 1758888000
                },
                {
                    "id": "TRN-0b84f967-6fb4-402b-a91a-5d53432e5641",
                    "posted": 1758888000,
                    "amount": "2370.82",
                    "description": "PTC INC PAYROLL PPD ID: XXXXXX6152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1758888000
                },
                {
                    "id": "TRN-6240ca33-6c9a-47b9-8e9b-7e4608e58042",
                    "posted": 1758715200,
                    "amount": "-67.96",
                    "description": "AMZ_STORECRD_PMT PAYMENT XXXXXXXXXXX9945 WEB ID: XXXXXX2001",
                    "payee": "Amazon Store Card",
                    "memo": "",
                    "transacted_at": 1758715200
                },
                {
                    "id": "TRN-1a01ce0e-606c-42d2-a099-6af7a319d8e6",
                    "posted": 1758542400,
                    "amount": "-798.69",
                    "description": "CHASE CREDIT CRD AUTOPAY PPD ID: XXXXXX9224",
                    "payee": "Chase Credit Card",
                    "memo": "",
                    "transacted_at": 1758542400
                },
                {
                    "id": "TRN-7bddbf46-86a6-4d75-9e85-ecadc61e860f",
                    "posted": 1758542400,
                    "amount": "-94.99",
                    "description": "VERIZON PAYMENTREC XXXXXXXXX0001 WEB ID: XXXXXX7101",
                    "payee": "Verizon",
                    "memo": "",
                    "transacted_at": 1758369600
                },
                {
                    "id": "TRN-ffe37612-e319-4355-8ebf-8c1409a42a9c",
                    "posted": 1757678400,
                    "amount": "2305.47",
                    "description": "PTC INC PAYROLL PPD ID: XXXXXX6152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1757678400
                },
                {
                    "id": "TRN-f9ed42b7-ed25-4eee-9424-df25af62b38d",
                    "posted": 1757505600,
                    "amount": "-44.70",
                    "description": "NGRID06 NGRID06WEB XXXXXX4013 WEB ID: XXXXXX4002",
                    "payee": "National Grid",
                    "memo": "",
                    "transacted_at": 1757505600
                },
                {
                    "id": "TRN-9934de6d-a3eb-43de-aff9-da605d94d2b7",
                    "posted": 1757332800,
                    "amount": "273.90",
                    "description": "VENMO CASHOUT PPD ID: XXXXXX1992",
                    "payee": "Transfer from Venmo",
                    "memo": "",
                    "transacted_at": 1757160000
                },
                {
                    "id": "TRN-673cb90c-433d-42f3-8cdf-53274316bab8",
                    "posted": 1756814400,
                    "amount": "-1036.05",
                    "description": "APPLECARD GSBANK PAYMENT XXXX5132 WEB ID: XXXXXX9999",
                    "payee": "Apple Credit Card",
                    "memo": "",
                    "transacted_at": 1756814400
                },
                {
                    "id": "TRN-d4370692-d205-440f-92b2-d5fdfafcb79c",
                    "posted": 1756814400,
                    "amount": "-3075.00",
                    "description": "MOUNTVERNON-FR37 WEB PMTS BM4Y6K WEB ID: XXXXXX6709",
                    "payee": "Mountvernon Web Y",
                    "memo": "",
                    "transacted_at": 1756814400
                },
                {
                    "id": "TRN-f1d76204-061a-4e4b-a727-d5bf1b87ba1b",
                    "posted": 1756814400,
                    "amount": "-1500.00",
                    "description": "VANGUARD BUY INVESTMENT PPD ID: VMC PUR",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1756555200
                },
                {
                    "id": "TRN-c6b6e770-6ad8-4fb6-9737-fb400933f79d",
                    "posted": 1756468800,
                    "amount": "2370.81",
                    "description": "PTC INC PAYROLL PPD ID: XXXXXX6152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1756468800
                },
                {
                    "id": "TRN-1b9d28fb-3433-49aa-af96-07c418cf3e9f",
                    "posted": 1756382400,
                    "amount": "-162.93",
                    "description": "EVERSOURCE WEB_PAY XXXXXXXXXX0725 WEB ID: XXXXXX2013",
                    "payee": "Eversource Energy",
                    "memo": "",
                    "transacted_at": 1756382400
                },
                {
                    "id": "TRN-0c2dd7df-43ae-4700-933f-e2dc2a049a45",
                    "posted": 1756209600,
                    "amount": "-15.00",
                    "description": "Arbella Ins debitpmt PPD ID: FXXXXX6791",
                    "payee": "Arbella Insurance Debitpmt",
                    "memo": "",
                    "transacted_at": 1756209600
                },
                {
                    "id": "TRN-15c72f0e-3da3-474c-9645-91eb360f7ba8",
                    "posted": 1756123200,
                    "amount": "-197.59",
                    "description": "AMZ_STORECRD_PMT PAYMENT XXXXXXXXXXX9945 WEB ID: XXXXXX2001",
                    "payee": "Amazon Store Card",
                    "memo": "",
                    "transacted_at": 1756123200
                },
                {
                    "id": "TRN-ad51ce26-460a-4d9d-9573-ef935852105b",
                    "posted": 1755864000,
                    "amount": "-709.16",
                    "description": "CHASE CREDIT CRD AUTOPAY PPD ID: XXXXXX9224",
                    "payee": "Chase Credit Card",
                    "memo": "",
                    "transacted_at": 1755864000
                },
                {
                    "id": "TRN-24f02d08-d3cd-443d-81c1-421052a41ef4",
                    "posted": 1755691200,
                    "amount": "-94.99",
                    "description": "VERIZON PAYMENTREC XXXXXXXXX0001 WEB ID: XXXXXX7101",
                    "payee": "Verizon",
                    "memo": "",
                    "transacted_at": 1755691200
                },
                {
                    "id": "TRN-cd30127a-cc00-49c3-a32c-12e9092600e3",
                    "posted": 1755518400,
                    "amount": "428.14",
                    "description": "VENMO CASHOUT PPD ID: XXXXXX1992",
                    "payee": "Transfer from Venmo",
                    "memo": "",
                    "transacted_at": 1755518400
                },
                {
                    "id": "TRN-8bbb465f-488d-494a-9ced-1c343364cd6e",
                    "posted": 1755259200,
                    "amount": "2370.82",
                    "description": "PTC INC PAYROLL PPD ID: XXXXXX6152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1755259200
                },
                {
                    "id": "TRN-eb5fe8ff-cdc1-43ca-86d4-aab5dd97a449",
                    "posted": 1754913600,
                    "amount": "-24.18",
                    "description": "NGRID06 NGRID06WEB XXXXXX4013 WEB ID: XXXXXX4002",
                    "payee": "National Grid",
                    "memo": "",
                    "transacted_at": 1754740800
                },
                {
                    "id": "TRN-4b7cf72e-9ab9-4909-bcb8-a817ffccbdf5",
                    "posted": 1754395200,
                    "amount": "-3075.00",
                    "description": "MOUNTVERNON-FR37 WEB PMTS T9RX2K WEB ID: XXXXXX6709",
                    "payee": "Mountvernon Web T",
                    "memo": "",
                    "transacted_at": 1754395200
                },
                {
                    "id": "TRN-0d46176c-1815-4581-a979-a6536c857fa8",
                    "posted": 1754308800,
                    "amount": "-1500.00",
                    "description": "VANGUARD BUY INVESTMENT PPD ID: VMC PUR",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1754136000
                },
                {
                    "id": "TRN-f6060938-8272-4fc7-968f-84d6fa767f8a",
                    "posted": 1754049600,
                    "amount": "-474.60",
                    "description": "APPLECARD GSBANK PAYMENT XXXX5132 WEB ID: XXXXXX9999",
                    "payee": "Apple Credit Card",
                    "memo": "",
                    "transacted_at": 1754049600
                },
                {
                    "id": "TRN-cba2cfcf-f03f-44d3-8531-27411c1e3bd2",
                    "posted": 1754049600,
                    "amount": "2305.45",
                    "description": "PTC INC PAYROLL PPD ID: XXXXXX6152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1754049600
                },
                {
                    "id": "TRN-00622db4-6257-44c6-b15f-11b341c04bb0",
                    "posted": 1753790400,
                    "amount": "-126.92",
                    "description": "EVERSOURCE WEB_PAY XXXXXXXXXX0825 WEB ID: XXXXXX2013",
                    "payee": "Eversource Energy",
                    "memo": "",
                    "transacted_at": 1753790400
                },
                {
                    "id": "TRN-5b273cdb-ca93-4c99-a1cd-dd426c7e16d4",
                    "posted": 1753790400,
                    "amount": "-10.00",
                    "description": "Zelle payment to Juliana Burns JPM99bhdi7xr",
                    "payee": "Zelle Transfer to Juliana Burns Jpm99bhdi7xr",
                    "memo": "",
                    "transacted_at": 1753704000
                },
                {
                    "id": "TRN-bd928b8a-1e23-4807-9170-705cd1fe2738",
                    "posted": 1753704000,
                    "amount": "-15.00",
                    "description": "Arbella Ins debitpmt PPD ID: FXXXXX6791",
                    "payee": "Arbella Insurance Debitpmt",
                    "memo": "",
                    "transacted_at": 1753531200
                },
                {
                    "id": "TRN-4d7adf4d-c64c-4112-98da-76696a273818",
                    "posted": 1753358400,
                    "amount": "-188.27",
                    "description": "AMZ_STORECRD_PMT PAYMENT XXXXXXXXXXX9945 WEB ID: XXXXXX2001",
                    "payee": "Amazon Store Card",
                    "memo": "",
                    "transacted_at": 1753358400
                },
                {
                    "id": "TRN-b7486aaa-8eea-49d6-aa2c-b6e0734fc248",
                    "posted": 1753185600,
                    "amount": "-1595.09",
                    "description": "CHASE CREDIT CRD AUTOPAY PPD ID: XXXXXX9224",
                    "payee": "Chase Credit Card",
                    "memo": "",
                    "transacted_at": 1753185600
                },
                {
                    "id": "TRN-73ad12f0-7dae-4f56-a2ab-c104dbab6b63",
                    "posted": 1753185600,
                    "amount": "-94.99",
                    "description": "VERIZON PAYMENTREC XXXXXXXXX0001 WEB ID: XXXXXX7101",
                    "payee": "Verizon",
                    "memo": "",
                    "transacted_at": 1753185600
                },
                {
                    "id": "TRN-df0b575d-be14-41f7-a70d-2b917ca1d8c6",
                    "posted": 1752840000,
                    "amount": "2774.67",
                    "description": "PTC INC PAYROLL PPD ID: XXXXXX6152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1752840000
                },
                {
                    "id": "TRN-d7d2f79b-01fa-4519-9b09-9553bd0d1c7b",
                    "posted": 1752235200,
                    "amount": "-24.44",
                    "description": "NGRID06 NGRID06WEB XXXXXX4013 WEB ID: XXXXXX4002",
                    "payee": "National Grid",
                    "memo": "",
                    "transacted_at": 1752235200
                },
                {
                    "id": "TRN-4218bedc-9ecd-4d69-91e9-a141cb7ae9b6",
                    "posted": 1751544000,
                    "amount": "-3178.62",
                    "description": "MOUNTVERNON-FR37 WEB PMTS RVT0WJ WEB ID: XXXXXX6709",
                    "payee": "Mountvernon Web",
                    "memo": "",
                    "transacted_at": 1751544000
                },
                {
                    "id": "TRN-134cbdf7-df8f-4d7e-9c72-58b804f02297",
                    "posted": 1751544000,
                    "amount": "2709.32",
                    "description": "PTC INC PAYROLL PPD ID: XXXXXX6152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1751544000
                },
                {
                    "id": "TRN-db07d0d5-a446-4c87-bba6-05dc5fe353db",
                    "posted": 1751457600,
                    "amount": "-1500.00",
                    "description": "VANGUARD BUY INVESTMENT PPD ID: VMC PUR",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1751457600
                },
                {
                    "id": "TRN-edec6068-afd8-4244-8a75-a726b4262418",
                    "posted": 1751371200,
                    "amount": "-1201.84",
                    "description": "APPLECARD GSBANK PAYMENT XXXX5132 WEB ID: XXXXXX9999",
                    "payee": "Apple Credit Card",
                    "memo": "",
                    "transacted_at": 1751371200
                },
                {
                    "id": "TRN-1a2bf0b8-ccba-4eab-8c4c-a3a8f6246cee",
                    "posted": 1751025600,
                    "amount": "-146.39",
                    "description": "EVERSOURCE WEB_PAY 93153380060625 WEB ID: 1202042013",
                    "payee": "Eversource Energy",
                    "memo": "",
                    "transacted_at": 1751025600
                },
                {
                    "id": "TRN-0b7bd94c-7235-4831-b37a-38644071af09",
                    "posted": 1750939200,
                    "amount": "-15.00",
                    "description": "Arbella Ins debitpmt PPD ID: FXXXXX6791",
                    "payee": "Arbella Insurance Debitpmt",
                    "memo": "",
                    "transacted_at": 1750939200
                },
                {
                    "id": "TRN-7e8dadc2-7173-423c-a3a1-2784c207ed00",
                    "posted": 1750766400,
                    "amount": "-201.22",
                    "description": "AMZ_STORECRD_PMT PAYMENT XXXXXXXXXXX9945 WEB ID: XXXXXX2001",
                    "payee": "Amazon Store Card",
                    "memo": "",
                    "transacted_at": 1750766400
                },
                {
                    "id": "TRN-0f001ab9-4528-4614-b9e2-b0e506f64927",
                    "posted": 1750680000,
                    "amount": "-31.86",
                    "description": "DISCOVER E-PAYMENT 8236 WEB ID: XXXXXX0270",
                    "payee": "Discover Credit Card",
                    "memo": "",
                    "transacted_at": 1750680000
                },
                {
                    "id": "TRN-4ca29913-3175-47d7-b18d-411c50c502a7",
                    "posted": 1750680000,
                    "amount": "-569.68",
                    "description": "CHASE CREDIT CRD AUTOPAY PPD ID: XXXXXX9224",
                    "payee": "Chase Credit Card",
                    "memo": "",
                    "transacted_at": 1750680000
                },
                {
                    "id": "TRN-10ffedfa-6d39-4342-b895-babda820ad44",
                    "posted": 1750680000,
                    "amount": "-177.00",
                    "description": "APPLE CASH SENT MONE 1INFINITELOOP CA 06/22",
                    "payee": "Transfer to Apple Pay",
                    "memo": "",
                    "transacted_at": 1750507200
                },
                {
                    "id": "TRN-35c646ae-6930-499b-a854-00ac95eaaa19",
                    "posted": 1750420800,
                    "amount": "-94.99",
                    "description": "VERIZON PAYMENTREC XXXXXXXXX0001 WEB ID: XXXXXX7101",
                    "payee": "Verizon",
                    "memo": "",
                    "transacted_at": 1750420800
                },
                {
                    "id": "TRN-b41153fb-1fab-40cd-a368-9b12b7b541a1",
                    "posted": 1750420800,
                    "amount": "2774.66",
                    "description": "PTC INC PAYROLL PPD ID: XXXXXX6152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1750334400
                },
                {
                    "id": "TRN-3a120dbb-0429-4dec-a8c4-a7eab75a3d6c",
                    "posted": 1750420800,
                    "amount": "-20.00",
                    "description": "VENMO* Ethan Visa Direct NY 06/18",
                    "payee": "Transfer to Venmo",
                    "memo": "",
                    "transacted_at": 1750248000
                },
                {
                    "id": "TRN-472ffa3b-091d-49d5-94a2-3b661b01fe97",
                    "posted": 1749556800,
                    "amount": "-25.64",
                    "description": "NGRID06 NGRID06WEB 8116794013 WEB ID: 9177984002",
                    "payee": "National Grid",
                    "memo": "",
                    "transacted_at": 1749556800
                },
                {
                    "id": "TRN-12ae28ef-19d0-4f13-b80e-8cf45c41b1b8",
                    "posted": 1749211200,
                    "amount": "2774.67",
                    "description": "PTC INC PAYROLL PPD ID: 1042866152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1749211200
                },
                {
                    "id": "TRN-ca7abe03-6aeb-4b2c-8911-eb9ff659a9c6",
                    "posted": 1748952000,
                    "amount": "-3075.00",
                    "description": "MOUNTVERNON-FR37 WEB PMTS HM4PNJ WEB ID: 9000326709",
                    "payee": "Mountvernon Web",
                    "memo": "",
                    "transacted_at": 1748952000
                },
                {
                    "id": "TRN-fe7cfee4-3dd7-4552-b4e1-aeefc0c0f253",
                    "posted": 1748865600,
                    "amount": "-500.95",
                    "description": "APPLECARD GSBANK PAYMENT 19775132 WEB ID: 9999999999",
                    "payee": "Apple Credit Card",
                    "memo": "",
                    "transacted_at": 1748865600
                },
                {
                    "id": "TRN-fbe21d8a-4398-4bcf-bd70-900f6f7840ca",
                    "posted": 1748865600,
                    "amount": "-1500.00",
                    "description": "VANGUARD BUY INVESTMENT PPD ID: VMC PUR",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1748692800
                },
                {
                    "id": "TRN-8899e7a4-132a-4eb3-b2ea-d3b7b7850deb",
                    "posted": 1748433600,
                    "amount": "-15.00",
                    "description": "Arbella Ins debitpmt PPD ID: F800146791",
                    "payee": "Arbella Insurance Debitpmt",
                    "memo": "",
                    "transacted_at": 1748433600
                },
                {
                    "id": "TRN-99322253-0f5e-4fb1-9033-19638c37db0c",
                    "posted": 1748433600,
                    "amount": "-190.36",
                    "description": "EVERSOURCE WEB_PAY 89460156050725 WEB ID: 1202042013",
                    "payee": "Eversource Energy",
                    "memo": "",
                    "transacted_at": 1748433600
                },
                {
                    "id": "TRN-82f17e85-9730-4a2c-bb90-710a43104b1c",
                    "posted": 1748347200,
                    "amount": "-174.86",
                    "description": "AMZ_STORECRD_PMT PAYMENT 604578119679945 WEB ID: 9130142001",
                    "payee": "Amazon Store Card",
                    "memo": "",
                    "transacted_at": 1748347200
                },
                {
                    "id": "TRN-c1d29fe0-1a91-4618-b4a2-6fd5386fcda6",
                    "posted": 1748001600,
                    "amount": "2774.66",
                    "description": "PTC INC PAYROLL PPD ID: 1042866152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1748001600
                },
                {
                    "id": "TRN-dcaae5fe-d382-4e93-83f8-eabe5ff6ab09",
                    "posted": 1747915200,
                    "amount": "-565.16",
                    "description": "CHASE CREDIT CRD AUTOPAY PPD ID: 4760039224",
                    "payee": "Chase Credit Card",
                    "memo": "",
                    "transacted_at": 1747915200
                },
                {
                    "id": "TRN-87fbd3a1-0812-44c5-aecb-00769f0b6113",
                    "posted": 1747742400,
                    "amount": "-94.99",
                    "description": "VERIZON PAYMENTREC 1569538770001 WEB ID: 9783397101",
                    "payee": "Verizon",
                    "memo": "",
                    "transacted_at": 1747742400
                },
                {
                    "id": "TRN-ef39cde8-ce1b-4452-94e5-e6c9382ca966",
                    "posted": 1747137600,
                    "amount": "-36.30",
                    "description": "NGRID06 NGRID06WEB 8116794013 WEB ID: 9177984002",
                    "payee": "National Grid",
                    "memo": "",
                    "transacted_at": 1747137600
                },
                {
                    "id": "TRN-707735ce-66f1-4539-a71a-75b005f874d9",
                    "posted": 1746792000,
                    "amount": "2774.67",
                    "description": "PTC INC PAYROLL PPD ID: 1042866152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1746792000
                },
                {
                    "id": "TRN-c24f9901-0cba-4210-8a0a-8a2e4fb5642c",
                    "posted": 1746187200,
                    "amount": "-3075.00",
                    "description": "MOUNTVERNON-FR37 WEB PMTS L44YFJ WEB ID: 9000326709",
                    "payee": "Mountvernon Web",
                    "memo": "",
                    "transacted_at": 1746187200
                },
                {
                    "id": "TRN-0f629324-8b35-4c13-a03f-c76d7abfe1cb",
                    "posted": 1746187200,
                    "amount": "-1500.00",
                    "description": "VANGUARD BUY INVESTMENT PPD ID: VMC PUR",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1746187200
                },
                {
                    "id": "TRN-96c36db3-e12d-4521-ba2e-94b4b5d68ab1",
                    "posted": 1746100800,
                    "amount": "-889.82",
                    "description": "APPLECARD GSBANK PAYMENT 19775132 WEB ID: 9999999999",
                    "payee": "Apple Credit Card",
                    "memo": "",
                    "transacted_at": 1746100800
                },
                {
                    "id": "TRN-b4fb6c43-9546-4ad3-99a7-ee898c972634",
                    "posted": 1745928000,
                    "amount": "-21.00",
                    "description": "APPLE CASH SENT MONE 1INFINITELOOP CA 04/28",
                    "payee": "Transfer to Apple Pay",
                    "memo": "",
                    "transacted_at": 1745755200
                },
                {
                    "id": "TRN-a2c14e39-73b4-485f-aa73-831fe436cdd9",
                    "posted": 1745841600,
                    "amount": "-35.68",
                    "description": "Arbella Ins debitpmt PPD ID: F800146791",
                    "payee": "Arbella Insurance Debitpmt",
                    "memo": "",
                    "transacted_at": 1745668800
                },
                {
                    "id": "TRN-03da60f9-5d07-4577-8780-13674f61e8b4",
                    "posted": 1745582400,
                    "amount": "2789.68",
                    "description": "PTC INC PAYROLL PPD ID: 1042866152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1745582400
                },
                {
                    "id": "TRN-354ec5f8-d1d0-4596-8394-1ac05cd91654",
                    "posted": 1745496000,
                    "amount": "-73.55",
                    "description": "AMZ_STORECRD_PMT PAYMENT 604578119679945 WEB ID: 9130142001",
                    "payee": "Amazon Store Card",
                    "memo": "",
                    "transacted_at": 1745496000
                },
                {
                    "id": "TRN-cf6e3ec0-7995-4e4f-89f9-a1781ce993e8",
                    "posted": 1745323200,
                    "amount": "-112.25",
                    "description": "CHASE CREDIT CRD AUTOPAY PPD ID: 4760039224",
                    "payee": "Chase Credit Card",
                    "memo": "",
                    "transacted_at": 1745323200
                },
                {
                    "id": "TRN-83e3d041-405a-4b23-a1d0-b5c40898b1c6",
                    "posted": 1745323200,
                    "amount": "-94.99",
                    "description": "VERIZON PAYMENTREC 1569538770001 WEB ID: 9783397101",
                    "payee": "Verizon",
                    "memo": "",
                    "transacted_at": 1745323200
                },
                {
                    "id": "TRN-95501402-ac56-4983-bdbd-bab1a1dc1a7a",
                    "posted": 1745323200,
                    "amount": "300.00",
                    "description": "$300 for New Checking",
                    "payee": "$300 for New Checking",
                    "memo": "",
                    "transacted_at": 1745323200
                },
                {
                    "id": "TRN-1d4ada04-f5ed-4227-b3ac-c635efa6face",
                    "posted": 1744632000,
                    "amount": "1105.00",
                    "description": "IRS TREAS 310 TAX REF PPD ID: 9111736946",
                    "payee": "Federal Tax Refund",
                    "memo": "",
                    "transacted_at": 1744459200
                },
                {
                    "id": "TRN-94985252-262e-4d45-ba2a-ddc6cf89271c",
                    "posted": 1744372800,
                    "amount": "221.00",
                    "description": "COMM. OF MASS. MASTTAXRFD PPD ID: E046002284",
                    "payee": "Commonwealth of Massachusetts Tax Refund",
                    "memo": "",
                    "transacted_at": 1744372800
                },
                {
                    "id": "TRN-842bc288-0d7d-4b28-9bec-2b9fbb5041ce",
                    "posted": 1744372800,
                    "amount": "2790.11",
                    "description": "PTC INC PAYROLL PPD ID: 1042866152",
                    "payee": "Inc Payroll",
                    "memo": "",
                    "transacted_at": 1744372800
                },
                {
                    "id": "TRN-96d430db-46e9-466f-97ae-26416f42d141",
                    "posted": 1744200000,
                    "amount": "-300.00",
                    "description": "VANGUARD BUY INVESTMENT 293470010180255 WEB ID: VMC PUR",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1744200000
                },
                {
                    "id": "TRN-4da32e71-6cec-4c62-aa64-0599011d8493",
                    "posted": 1744027200,
                    "amount": "1783.74",
                    "description": "Online Transfer 24313009513 from Citizens Checking ######4019 transaction #: 24313009513 04/07",
                    "payee": "Online Transfer",
                    "memo": "",
                    "transacted_at": 1744027200
                },
                {
                    "id": "TRN-49c68d26-0c9e-47be-9dc0-27ce2e4b7039",
                    "posted": 1743422400,
                    "amount": "-0.79",
                    "description": "VANGUARD ACCTVERIFY PPD ID: 9231945930",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1743249600
                },
                {
                    "id": "TRN-da2b5229-c5f2-435c-8347-e82793c2a4b9",
                    "posted": 1743422400,
                    "amount": "0.35",
                    "description": "VANGUARD ACCTVERIFY PPD ID: 9231945930",
                    "payee": "Account Verification Deposit from Vanguard",
                    "memo": "",
                    "transacted_at": 1743249600
                },
                {
                    "id": "TRN-df9f0188-3dad-4e1e-a564-e1a048bc2c1b",
                    "posted": 1743422400,
                    "amount": "0.44",
                    "description": "VANGUARD ACCTVERIFY PPD ID: 9231945930",
                    "payee": "Account Verification Deposit from Vanguard",
                    "memo": "",
                    "transacted_at": 1743249600
                },
                {
                    "id": "TRN-1af30f89-4381-49b1-bce1-d11c75a65b39",
                    "posted": 1743163200,
                    "amount": "1000.00",
                    "description": "Online Transfer 24212142328 from Citizens Checking ######4019 transaction #: 24212142328 03/28",
                    "payee": "Online Transfer",
                    "memo": "",
                    "transacted_at": 1743163200
                }
            ],
            "holdings": []
        },
        {
            "org": {
                "domain": "www.chase.com",
                "name": "Chase Bank",
                "sfin-url": "https://beta-bridge.simplefin.org/simplefin",
                "url": "https://www.chase.com",
                "id": "www.chase.com"
            },
            "id": "ACT-ca055bac-5660-430f-954f-923961aed06a",
            "name": "Chase Sapphire Preferred",
            "currency": "USD",
            "balance": "-744.20",
            "available-balance": "0.00",
            "balance-date": 1761485558,
            "transactions": [
                {
                    "id": "TRN-a46be416-65c7-470b-b2b0-8f3d85b8297a",
                    "posted": 1761142669,
                    "amount": "-115.92",
                    "description": "FACTOR75",
                    "payee": "Factor",
                    "memo": "",
                    "transacted_at": 1761134400
                },
                {
                    "id": "TRN-acaf8001-aa62-45dc-b9e2-6b5f6c14fadd",
                    "posted": 1761088923,
                    "amount": "990.87",
                    "description": "AUTOMATIC PAYMENT - THANK",
                    "payee": "Automatic Payment",
                    "memo": "",
                    "transacted_at": 1761048000
                },
                {
                    "id": "TRN-47bcb6ce-addf-480a-801a-25793456fbca",
                    "posted": 1760724358,
                    "amount": "-1.50",
                    "description": "SIMPLEFIN BRIDGE",
                    "payee": "Simplefin Bridge",
                    "memo": "",
                    "transacted_at": 1760643386
                },
                {
                    "id": "TRN-7c053712-dd7a-4260-beb8-6ede59f1888c",
                    "posted": 1760724359,
                    "amount": "-4.03",
                    "description": "BACKBLAZE INC",
                    "payee": "Backblaze",
                    "memo": "",
                    "transacted_at": 1760612140
                },
                {
                    "id": "TRN-eacc1d37-0986-4ee8-8702-fddd8e133acf",
                    "posted": 1760626575,
                    "amount": "-150.25",
                    "description": "STOP & SHOP 2489",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1760554195
                },
                {
                    "id": "TRN-fd733572-4da1-46ef-a373-dd493f8c92fd",
                    "posted": 1760538689,
                    "amount": "-115.92",
                    "description": "FACTOR75",
                    "payee": "Factor",
                    "memo": "",
                    "transacted_at": 1760541350
                },
                {
                    "id": "TRN-0493aad0-872e-45df-b7de-62929697efac",
                    "posted": 1760538690,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "MBTA",
                    "memo": "",
                    "transacted_at": 1760443200
                },
                {
                    "id": "TRN-22b4dcca-ddb5-4d2e-97d9-8ca0179556e6",
                    "posted": 1760293522,
                    "amount": "-6.00",
                    "description": "FORT WILLIAMS TMOBILE ATT",
                    "payee": "T-Mobile",
                    "memo": "",
                    "transacted_at": 1760184000
                },
                {
                    "id": "TRN-cc526626-1ca4-426f-b2ec-c44c936c6edb",
                    "posted": 1760365184,
                    "amount": "-68.55",
                    "description": "SHELL OIL XXXXXXX8006",
                    "payee": "Shell",
                    "memo": "",
                    "transacted_at": 1760192566
                },
                {
                    "id": "TRN-787ed8b1-24b4-4568-8df7-25c1a11ef70f",
                    "posted": 1760293524,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "MBTA",
                    "memo": "",
                    "transacted_at": 1760134389
                },
                {
                    "id": "TRN-daf2908e-22c4-44af-bf5c-7515c45f16a3",
                    "posted": 1760293523,
                    "amount": "-62.86",
                    "description": "TST* GRAFTON STREET PUB A",
                    "payee": "Grafton Street Pub",
                    "memo": "",
                    "transacted_at": 1760041728
                },
                {
                    "id": "TRN-734418b1-9d01-47fe-956b-6c72af6e71de",
                    "posted": 1760107148,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "MBTA",
                    "memo": "",
                    "transacted_at": 1760011200
                },
                {
                    "id": "TRN-980f6002-f813-48ba-8447-50945322c3f2",
                    "posted": 1760107147,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "MBTA",
                    "memo": "",
                    "transacted_at": 1760013875
                },
                {
                    "id": "TRN-ea6c5a5f-c9db-46b3-a1db-05f6e42ae90e",
                    "posted": 1760107149,
                    "amount": "-1.70",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "MBTA",
                    "memo": "",
                    "transacted_at": 1760031656
                },
                {
                    "id": "TRN-6de11967-10ef-469a-a126-dce2e3b2b657",
                    "posted": 1759845447,
                    "amount": "-10.61",
                    "description": "ADOBE  *800-833-6687",
                    "payee": "Adobe",
                    "memo": "",
                    "transacted_at": 1759659560
                },
                {
                    "id": "TRN-dee64ba2-2c8c-454d-8eb8-88a814312477",
                    "posted": 1759501468,
                    "amount": "-2.40",
                    "description": "KEOLIS MBTA COMM RAIL",
                    "payee": "Keolis Mbta Comm Rail",
                    "memo": "",
                    "transacted_at": 1759434365
                },
                {
                    "id": "TRN-3af852f3-d03c-4656-a9e9-ed5f3c13fedf",
                    "posted": 1760017897,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1759406400
                },
                {
                    "id": "TRN-451020f4-f2a6-4b04-aed9-a45e2262085f",
                    "posted": 1760017898,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1759406400
                },
                {
                    "id": "TRN-3fad588c-c5a9-4a04-8bf9-19f9e47fda76",
                    "posted": 1759418355,
                    "amount": "-2.40",
                    "description": "COMMUTER RAIL SOUTH",
                    "payee": "Commuter Rail South",
                    "memo": "",
                    "transacted_at": 1759256321
                },
                {
                    "id": "TRN-b519c1b0-1b93-427d-81af-e0f038ce4025",
                    "posted": 1759333717,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1759254977
                },
                {
                    "id": "TRN-1fa297e4-fde9-4b76-83f8-72941a5fb790",
                    "posted": 1759333718,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1759233600
                },
                {
                    "id": "TRN-9d1b731c-a690-42b7-b5e7-1b89ef885e50",
                    "posted": 1759082258,
                    "amount": "-143.48",
                    "description": "CL *Chase Travel",
                    "payee": "Chase Travel",
                    "memo": "",
                    "transacted_at": 1758920648
                },
                {
                    "id": "TRN-3337fdf1-9b10-4db7-a93b-b7577719ecb7",
                    "posted": 1759082259,
                    "amount": "-39.38",
                    "description": "CL *Chase Travel",
                    "payee": "Chase Travel",
                    "memo": "",
                    "transacted_at": 1758920511
                },
                {
                    "id": "TRN-b8419c91-f52d-4143-8133-5412e77ede48",
                    "posted": 1758723758,
                    "amount": "-115.92",
                    "description": "FACTOR75",
                    "payee": "Factor",
                    "memo": "",
                    "transacted_at": 1758727420
                },
                {
                    "id": "TRN-87903e8a-44ec-4278-a742-c7a2ceddab3d",
                    "posted": 1758456000,
                    "amount": "798.69",
                    "description": "AUTOMATIC PAYMENT - THANK",
                    "payee": "Automatic Payment",
                    "memo": "",
                    "transacted_at": 1758456000
                },
                {
                    "id": "TRN-d11e60c0-ab10-4791-b320-1f99af870f66",
                    "posted": 1758482465,
                    "amount": "-8.98",
                    "description": "7-ELEVEN 37367",
                    "payee": "7-Eleven",
                    "memo": "",
                    "transacted_at": 1758233854
                },
                {
                    "id": "TRN-3ad69d5d-d729-499c-a0a1-96f27b6d55f8",
                    "posted": 1758294761,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1758218537
                },
                {
                    "id": "TRN-f805f543-2e50-4462-a777-9642d032be43",
                    "posted": 1758294762,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1758196800
                },
                {
                    "id": "TRN-c660d533-a8ab-45af-97f3-48bbd64ca386",
                    "posted": 1758119524,
                    "amount": "-94.93",
                    "description": "FACTOR75",
                    "payee": "Factor",
                    "memo": "",
                    "transacted_at": 1758110400
                },
                {
                    "id": "TRN-8fe208f9-5ec0-470e-8e7c-020e32a1c94f",
                    "posted": 1758119525,
                    "amount": "-1.50",
                    "description": "SIMPLEFIN BRIDGE",
                    "payee": "Simplefin Bridge",
                    "memo": "",
                    "transacted_at": 1758051348
                },
                {
                    "id": "TRN-69df8dc4-04ff-401b-91e7-eba1fe26027d",
                    "posted": 1758119523,
                    "amount": "-4.03",
                    "description": "BACKBLAZE INC",
                    "payee": "Backblaze",
                    "memo": "",
                    "transacted_at": 1758019596
                },
                {
                    "id": "TRN-1f07a8d5-f1e2-4a2f-a969-af41d0b48d42",
                    "posted": 1757688946,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1757614223
                },
                {
                    "id": "TRN-844885be-cca6-4851-a188-151a7f36c434",
                    "posted": 1757517044,
                    "amount": "-118.91",
                    "description": "FACTOR75",
                    "payee": "Factor",
                    "memo": "",
                    "transacted_at": 1757518250
                },
                {
                    "id": "TRN-d30e42ea-0044-448e-9a68-4ff65b9f539d",
                    "posted": 1757340432,
                    "amount": "-23.11",
                    "description": "LUCKY STRIKE - 785 - BOST",
                    "payee": "Lucky Strike Bost",
                    "memo": "",
                    "transacted_at": 1757272731
                },
                {
                    "id": "TRN-3198bcc4-bfd9-4c25-9708-695c8c89715a",
                    "posted": 1757340431,
                    "amount": "-1.70",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1757269902
                },
                {
                    "id": "TRN-62745a92-a10d-4aac-aa7e-cb842759a11e",
                    "posted": 1757270134,
                    "amount": "-10.61",
                    "description": "ADOBE  *800-833-6687",
                    "payee": "Adobe",
                    "memo": "",
                    "transacted_at": 1757079153
                },
                {
                    "id": "TRN-9d00b44f-36a6-4118-9481-3db4a686a882",
                    "posted": 1757083777,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1756987200
                },
                {
                    "id": "TRN-42a1f5b4-65be-4fd4-a038-b21991eb5a14",
                    "posted": 1757083778,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1756987200
                },
                {
                    "id": "TRN-40c175c0-a9b9-4a13-b20f-90bbb94520e3",
                    "posted": 1757083776,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1757009228
                },
                {
                    "id": "TRN-5866a818-1794-4e39-897f-9fb63867fdee",
                    "posted": 1756914536,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1756835689
                },
                {
                    "id": "TRN-718c6f85-1fb2-4d26-bee7-a2465b759f3d",
                    "posted": 1756914537,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1756814400
                },
                {
                    "id": "TRN-616d2ed8-4304-4b40-bf0d-8c93636d03a4",
                    "posted": 1756914535,
                    "amount": "-151.26",
                    "description": "TST* E.R. BRADLEY'S SALOO",
                    "payee": "E R Bradley's Saloo",
                    "memo": "",
                    "transacted_at": 1756737372
                },
                {
                    "id": "TRN-c9ed432a-588e-40ce-836d-bb0c6fcca0da",
                    "posted": 1756737853,
                    "amount": "-39.05",
                    "description": "PUBLIX #413",
                    "payee": "Publix",
                    "memo": "",
                    "transacted_at": 1756641864
                },
                {
                    "id": "TRN-12a4c434-e742-4cd2-adfe-9667b707fec9",
                    "posted": 1756737854,
                    "amount": "-3.51",
                    "description": "BLUEBIK*1 RIDE",
                    "payee": "Bluebik Ride",
                    "memo": "",
                    "transacted_at": 1756641600
                },
                {
                    "id": "TRN-acb0b6b1-58a9-4254-9c7c-e6bcf064c4f3",
                    "posted": 1756665257,
                    "amount": "-141.24",
                    "description": "SQ *JUPITER OUTDOOR CENTE",
                    "payee": "Jupiter Outdoor Cente",
                    "memo": "",
                    "transacted_at": 1756568648
                },
                {
                    "id": "TRN-38b76b8a-b46f-4af8-aa82-5a8a4843aa50",
                    "posted": 1756665256,
                    "amount": "-92.20",
                    "description": "ELISABETTAS RIST. WPB",
                    "payee": "Elisabettas Rist",
                    "memo": "",
                    "transacted_at": 1756494664
                },
                {
                    "id": "TRN-391c48af-1056-4bdd-9c90-254cac932ce6",
                    "posted": 1756665254,
                    "amount": "-22.85",
                    "description": "GREENS PHARMACY OF PALM B",
                    "payee": "Greens Pharmacy of Palm",
                    "memo": "",
                    "transacted_at": 1756472237
                },
                {
                    "id": "TRN-f2d00e82-7c4a-42ca-ab5f-d3870229c6da",
                    "posted": 1756389674,
                    "amount": "-11.84",
                    "description": "CLOUDFLARE",
                    "payee": "Cloudflare",
                    "memo": "",
                    "transacted_at": 1756408260
                },
                {
                    "id": "TRN-4517118f-8bba-45b8-b1e8-99352111baaa",
                    "posted": 1756665255,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1756403837
                },
                {
                    "id": "TRN-6c87fb22-22b9-4d0b-be1f-8638d79f8019",
                    "posted": 1756305100,
                    "amount": "-118.91",
                    "description": "FACTOR75",
                    "payee": "Factor",
                    "memo": "",
                    "transacted_at": 1756296000
                },
                {
                    "id": "TRN-749fc847-b3f1-4313-a9db-faba71d57271",
                    "posted": 1756134801,
                    "amount": "-8.72",
                    "description": "BLUEBIK*2 RIDES",
                    "payee": "Bluebik Rides",
                    "memo": "",
                    "transacted_at": 1756036800
                },
                {
                    "id": "TRN-1f1d11d6-d6ab-4105-a73e-35d6f78c586f",
                    "posted": 1756060350,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1755992490
                },
                {
                    "id": "TRN-510fdf12-4fe5-45d1-81e3-762b2e0eb682",
                    "posted": 1756060351,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1755992479
                },
                {
                    "id": "TRN-b9e6c1ec-1533-4da9-a7cf-2b101dd1e905",
                    "posted": 1756060352,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1755975575
                },
                {
                    "id": "TRN-e4f689fc-c91d-4dc0-bcf0-b28a55da6ec8",
                    "posted": 1755874610,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1755799628
                },
                {
                    "id": "TRN-83b06d3b-6f52-4e06-b8f4-d3017a09153d",
                    "posted": 1755819882,
                    "amount": "709.16",
                    "description": "AUTOMATIC PAYMENT - THANK",
                    "payee": "Automatic Payment",
                    "memo": "",
                    "transacted_at": 1755777600
                },
                {
                    "id": "TRN-40d1bea2-0156-4bc5-a304-295f4d8f9385",
                    "posted": 1755702976,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1755626796
                },
                {
                    "id": "TRN-4a472edc-055f-4ef2-95c6-c8362cb98f8e",
                    "posted": 1755541323,
                    "amount": "-4.78",
                    "description": "BLUEBIK*1 RIDE",
                    "payee": "Bluebik Ride",
                    "memo": "",
                    "transacted_at": 1755432000
                },
                {
                    "id": "TRN-b370f0bb-5b41-4b2a-9c3d-5f33f6b98c60",
                    "posted": 1755541324,
                    "amount": "-1.50",
                    "description": "SIMPLEFIN BRIDGE",
                    "payee": "Simplefin Bridge",
                    "memo": "",
                    "transacted_at": 1755372966
                },
                {
                    "id": "TRN-97be9584-0404-4430-a2d8-4cff1e853848",
                    "posted": 1755455462,
                    "amount": "-2.50",
                    "description": "BACKBLAZE INC",
                    "payee": "Backblaze",
                    "memo": "",
                    "transacted_at": 1755347586
                },
                {
                    "id": "TRN-751e02ac-0986-4f06-b3ab-4d33dd835245",
                    "posted": 1755455463,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1755294882
                },
                {
                    "id": "TRN-0fc2b204-d8ac-4345-93bb-2956c9ee347b",
                    "posted": 1755184013,
                    "amount": "-181.40",
                    "description": "STOP & SHOP 2489",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1755117681
                },
                {
                    "id": "TRN-a5534dc0-0e2a-47ac-a881-f03016d29f3c",
                    "posted": 1755097251,
                    "amount": "-118.91",
                    "description": "FACTOR75",
                    "payee": "Factor",
                    "memo": "",
                    "transacted_at": 1755094820
                },
                {
                    "id": "TRN-9cdb4c29-f68b-4956-ae2e-f372b41b0889",
                    "posted": 1755097252,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1755021908
                },
                {
                    "id": "TRN-c4d2054b-4402-4349-8470-9d6dd8ea3309",
                    "posted": 1754925417,
                    "amount": "-127.98",
                    "description": "TARGET        XXXX4423",
                    "payee": "Target",
                    "memo": "",
                    "transacted_at": 1754839625
                },
                {
                    "id": "TRN-8ff0c373-d1c5-42ef-a654-156e6a9a6540",
                    "posted": 1754487729,
                    "amount": "-78.44",
                    "description": "FACTOR75",
                    "payee": "Factor",
                    "memo": "",
                    "transacted_at": 1754481600
                },
                {
                    "id": "TRN-d1f705cb-2f5c-40a6-9d26-37403c9bf350",
                    "posted": 1754487728,
                    "amount": "-10.61",
                    "description": "ADOBE  *800-833-6687",
                    "payee": "Adobe",
                    "memo": "",
                    "transacted_at": 1754392628
                },
                {
                    "id": "TRN-93080760-d123-4517-b39d-633b16d01f6c",
                    "posted": 1754322761,
                    "amount": "-191.98",
                    "description": "STOP & SHOP 2489",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1754242043
                },
                {
                    "id": "TRN-73c6abfb-387d-46b2-8d6e-a4a5f4334b02",
                    "posted": 1754246094,
                    "amount": "-3.18",
                    "description": "STEAMGAMES.COM 4259522985",
                    "payee": "Steam",
                    "memo": "",
                    "transacted_at": 1754084019
                },
                {
                    "id": "TRN-436112a7-ea8a-4a67-82b8-4e5b90273afd",
                    "posted": 1754246095,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMERVIL",
                    "payee": "Par Wings Over Somervil",
                    "memo": "",
                    "transacted_at": 1753992452
                },
                {
                    "id": "TRN-1ddc15f6-005e-49d0-a418-12b776f98214",
                    "posted": 1753801543,
                    "amount": "-0.14",
                    "description": "BCF Etsy Uplift",
                    "payee": "Etsy Uplift",
                    "memo": "",
                    "transacted_at": 1753737934
                },
                {
                    "id": "TRN-f7a5d9ed-c843-430c-a25d-1410597e62b3",
                    "posted": 1753801542,
                    "amount": "-31.86",
                    "description": "Etsy.com*Travelization",
                    "payee": "Etsy",
                    "memo": "",
                    "transacted_at": 1753737899
                },
                {
                    "id": "TRN-a35d3c0d-01a2-4a04-92f4-8456398911c3",
                    "posted": 1753641134,
                    "amount": "-14.18",
                    "description": "CLOUDFLARE",
                    "payee": "Cloudflare",
                    "memo": "",
                    "transacted_at": 1753629900
                },
                {
                    "id": "TRN-fdfa430e-4259-4778-aac5-c42625a91f27",
                    "posted": 1753367462,
                    "amount": "-17.84",
                    "description": "FIVE GUYS MA 1753 ECOMM",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1753304321
                },
                {
                    "id": "TRN-c15a0ed2-7154-430e-8b14-0c5f04293fbc",
                    "posted": 1753367463,
                    "amount": "-67.14",
                    "description": "SHELL OIL XXXXXXX9002",
                    "payee": "Shell",
                    "memo": "",
                    "transacted_at": 1753208428
                },
                {
                    "id": "TRN-5e9172f7-2097-43d2-bdd9-8057b31a617a",
                    "posted": 1753284654,
                    "amount": "-16.05",
                    "description": "PRESSEDCAFE",
                    "payee": "Pressedcafe",
                    "memo": "",
                    "transacted_at": 1753185167
                },
                {
                    "id": "TRN-6041767c-bf5f-4a53-b19c-5ad09f9a8cf4",
                    "posted": 1753099200,
                    "amount": "1595.09",
                    "description": "AUTOMATIC PAYMENT - THANK",
                    "payee": "Automatic Payment",
                    "memo": "",
                    "transacted_at": 1753099200
                },
                {
                    "id": "TRN-76b2b10f-94d1-4f0c-bc33-74f499c26cb7",
                    "posted": 1753197202,
                    "amount": "-41.38",
                    "description": "HERTZ CAR RENTAL",
                    "payee": "Hertz Car Rental",
                    "memo": "",
                    "transacted_at": 1753099200
                },
                {
                    "id": "TRN-c02095da-1af1-4421-b92c-896739b6b655",
                    "posted": 1753036264,
                    "amount": "-46.37",
                    "description": "76 - RONS OIL CO 1",
                    "payee": "Ron's Oil Co",
                    "memo": "",
                    "transacted_at": 1752934077
                },
                {
                    "id": "TRN-13c817dc-19f5-4578-a0f6-6d57e6605fe6",
                    "posted": 1753115674,
                    "amount": "-41.69",
                    "description": "SHELL OIL XXXXXXX8903",
                    "payee": "Shell",
                    "memo": "",
                    "transacted_at": 1752955438
                },
                {
                    "id": "TRN-b9fc1b90-af8e-4a91-8040-33a3dc6f2420",
                    "posted": 1753115673,
                    "amount": "-29.88",
                    "description": "ELISES EATERY",
                    "payee": "Elises Eatery",
                    "memo": "",
                    "transacted_at": 1752868274
                },
                {
                    "id": "TRN-2a69f5c0-7eb0-474c-ad1f-2053df53ff7e",
                    "posted": 1752767038,
                    "amount": "-22.50",
                    "description": "SQ *KHOB KUN",
                    "payee": "Khob Kun",
                    "memo": "",
                    "transacted_at": 1752700044
                },
                {
                    "id": "TRN-d38393fd-bba3-4bac-b3fe-0d0668fa3bd2",
                    "posted": 1752767036,
                    "amount": "-1.50",
                    "description": "SIMPLEFIN BRIDGE",
                    "payee": "Simplefin Bridge",
                    "memo": "",
                    "transacted_at": 1752694563
                },
                {
                    "id": "TRN-9ecbf498-dd94-4276-824a-007dbba6185c",
                    "posted": 1752850099,
                    "amount": "-10.00",
                    "description": "OR PARKS AND RECREATION",
                    "payee": "And Recreation",
                    "memo": "",
                    "transacted_at": 1752673878
                },
                {
                    "id": "TRN-27720340-a7df-4733-9b4e-ef9a6248a4fb",
                    "posted": 1752767037,
                    "amount": "-1.52",
                    "description": "BACKBLAZE INC",
                    "payee": "Backblaze",
                    "memo": "",
                    "transacted_at": 1752663574
                },
                {
                    "id": "TRN-23a0de59-8cf5-42fc-a03c-98d42055b234",
                    "posted": 1752678740,
                    "amount": "-56.01",
                    "description": "FRED M FUEL #9464   Q76",
                    "payee": "Fred Meyer Fuel",
                    "memo": "",
                    "transacted_at": 1752606156
                },
                {
                    "id": "TRN-db260557-3155-4ddb-bbe0-6b740ef6fe9b",
                    "posted": 1752678741,
                    "amount": "-16.20",
                    "description": "TST*ALLRED HOTEL - NEWPO",
                    "payee": "Allred Hotel Newpo",
                    "memo": "",
                    "transacted_at": 1752525955
                },
                {
                    "id": "TRN-e4088409-b87b-4766-b418-095f5b179ca5",
                    "posted": 1752511221,
                    "amount": "-12.00",
                    "description": "OR PARKS ECOLA STATE PARK",
                    "payee": "Ecola State Park",
                    "memo": "",
                    "transacted_at": 1752424066
                },
                {
                    "id": "TRN-de07cd73-fc8f-4e13-a3f3-edd7934eccd5",
                    "posted": 1752429285,
                    "amount": "-2.80",
                    "description": "HOP*00ZCR44 TRIMET 70",
                    "payee": "TriMet",
                    "memo": "",
                    "transacted_at": 1752338923
                },
                {
                    "id": "TRN-1c79f9af-3ac2-4649-b594-20d1c676abdb",
                    "posted": 1752511220,
                    "amount": "-113.22",
                    "description": "NORTHWEST PORTLAND",
                    "payee": "Northwest Portland",
                    "memo": "",
                    "transacted_at": 1752321600
                },
                {
                    "id": "TRN-71067c77-3f8f-42a2-a104-1a6732771e60",
                    "posted": 1752429283,
                    "amount": "-16.05",
                    "description": "PRESSEDCAFE",
                    "payee": "Pressedcafe",
                    "memo": "",
                    "transacted_at": 1752241118
                },
                {
                    "id": "TRN-9efbdda8-8143-4f63-8cdc-f7be68edd555",
                    "posted": 1752429284,
                    "amount": "-2.40",
                    "description": "MBTA-XXXXXXXX2206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1752243008
                },
                {
                    "id": "TRN-a28c059e-f264-4058-ad50-78a78ecc2296",
                    "posted": 1752160823,
                    "amount": "-176.52",
                    "description": "CL *Chase Travel",
                    "payee": "Chase Travel",
                    "memo": "",
                    "transacted_at": 1752009023
                },
                {
                    "id": "TRN-01c4985b-1c93-4631-8c18-5f47b4aa2ae5",
                    "posted": 1751895646,
                    "amount": "-10.61",
                    "description": "ADOBE  *800-833-6687",
                    "payee": "Adobe",
                    "memo": "",
                    "transacted_at": 1751712696
                },
                {
                    "id": "TRN-71486578-b706-4397-bda9-267559ff00c3",
                    "posted": 1750949138,
                    "amount": "-2.68",
                    "description": "NORTHLINK M1 LTD",
                    "payee": "Northlink",
                    "memo": "",
                    "transacted_at": 1750852800
                },
                {
                    "id": "TRN-399d2a95-7832-4290-a800-c971f9f2c1dd",
                    "posted": 1750462911,
                    "amount": "569.68",
                    "description": "AUTOMATIC PAYMENT - THANK",
                    "payee": "Automatic Payment",
                    "memo": "",
                    "transacted_at": 1750420800
                },
                {
                    "id": "TRN-73c11c51-fbb5-4999-b302-4646bd4c1a4a",
                    "posted": 1750431345,
                    "amount": "-76.77",
                    "description": "HIPCAMP.COM",
                    "payee": "Hipcamp.com",
                    "memo": "",
                    "transacted_at": 1750368632
                },
                {
                    "id": "TRN-bcb13dbe-f47d-48b9-8074-e20a8fbfd97b",
                    "posted": 1750431340,
                    "amount": "-43.05",
                    "description": "HIPCAMP.COM",
                    "payee": "Hipcamp.com",
                    "memo": "",
                    "transacted_at": 1750368027
                },
                {
                    "id": "TRN-38660b79-941c-4dc6-b408-fb78271359c8",
                    "posted": 1750431344,
                    "amount": "-49.63",
                    "description": "HIPCAMP.COM",
                    "payee": "Hipcamp.com",
                    "memo": "",
                    "transacted_at": 1750367403
                },
                {
                    "id": "TRN-5432d825-1e31-4586-9dbe-660d24bbf349",
                    "posted": 1750431343,
                    "amount": "-52.30",
                    "description": "HIPCAMP.COM",
                    "payee": "Hipcamp.com",
                    "memo": "",
                    "transacted_at": 1750366933
                },
                {
                    "id": "TRN-f1046068-6d98-4866-bd91-6df711f56512",
                    "posted": 1750431341,
                    "amount": "-44.71",
                    "description": "HIPCAMP.COM",
                    "payee": "Hipcamp.com",
                    "memo": "",
                    "transacted_at": 1750366657
                },
                {
                    "id": "TRN-0ce7afaa-7206-4140-a4b4-d3dc117e5ffd",
                    "posted": 1750431342,
                    "amount": "-47.89",
                    "description": "HIPCAMP.COM",
                    "payee": "Hipcamp.com",
                    "memo": "",
                    "transacted_at": 1750366368
                },
                {
                    "id": "TRN-5c56fbbb-2033-46b4-be8c-49a8e2b8cb6b",
                    "posted": 1750343910,
                    "amount": "-2.40",
                    "description": "COMMUTER RAIL SOUTH",
                    "payee": "Commuter Rail South",
                    "memo": "",
                    "transacted_at": 1750186631
                },
                {
                    "id": "TRN-e2d3ab98-b6c2-49d6-9601-159d8b2e68e1",
                    "posted": 1750949136,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1750161600
                },
                {
                    "id": "TRN-e5432a14-9cf7-4485-8776-94b58bccb93a",
                    "posted": 1750949137,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1750161600
                },
                {
                    "id": "TRN-2efcdd83-a829-4ac8-b190-543c2b025e05",
                    "posted": 1750161600,
                    "amount": "-1.50",
                    "description": "SIMPLEFIN BRIDGE",
                    "payee": "Simplefin Bridge",
                    "memo": "",
                    "transacted_at": 1750098906
                },
                {
                    "id": "TRN-41633d85-9fd3-4e33-a437-f5f61705cae1",
                    "posted": 1750172219,
                    "amount": "-1.27",
                    "description": "BACKBLAZE INC",
                    "payee": "Backblaze",
                    "memo": "",
                    "transacted_at": 1750072144
                },
                {
                    "id": "TRN-446adf8a-ebcd-4dc2-adaa-0206b5d924af",
                    "posted": 1750088592,
                    "amount": "-153.46",
                    "description": "STOP & SHOP 2489",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1749918402
                },
                {
                    "id": "TRN-84a35fbd-d747-4c31-9195-913fcd0f39fe",
                    "posted": 1750012156,
                    "amount": "-46.55",
                    "description": "PRESSEDCAFE",
                    "payee": "Pressedcafe",
                    "memo": "",
                    "transacted_at": 1749904763
                },
                {
                    "id": "TRN-7ac72372-9024-4c8f-8b8d-b643a599b48c",
                    "posted": 1749828553,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1749755823
                },
                {
                    "id": "TRN-5aafbd36-e8c3-4dea-bde2-178cff56dd8d",
                    "posted": 1749828554,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1749729600
                },
                {
                    "id": "TRN-425ad3f3-2582-4bde-84f0-3bdfedb34ea5",
                    "posted": 1749656626,
                    "amount": "-28.00",
                    "description": "SOUTH GARAGE",
                    "payee": "South Garage",
                    "memo": "",
                    "transacted_at": 1749577776
                },
                {
                    "id": "TRN-e501cc0d-8a6d-4f0a-9eda-c19cea4cc782",
                    "posted": 1749656625,
                    "amount": "-447.07",
                    "description": "HERTZ CAR RENTAL",
                    "payee": "Hertz Car Rental",
                    "memo": "",
                    "transacted_at": 1749508129
                },
                {
                    "id": "TRN-edb71eb0-cf4e-4ad5-a48a-a9c1e35bb129",
                    "posted": 1749485316,
                    "amount": "-20.00",
                    "description": "HARVARD PARKING",
                    "payee": "Harvard Parking",
                    "memo": "",
                    "transacted_at": 1749384000
                },
                {
                    "id": "TRN-75d25121-7c7c-476b-84db-163f09f3075d",
                    "posted": 1749407707,
                    "amount": "-11.00",
                    "description": "MIT PARKING & TRANS",
                    "payee": "Mit Parking & Trans",
                    "memo": "",
                    "transacted_at": 1749292409
                },
                {
                    "id": "TRN-79a169fa-7d40-44f5-aede-21312afdc3bf",
                    "posted": 1749407708,
                    "amount": "-160.42",
                    "description": "STOP & SHOP 2489",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1749230796
                },
                {
                    "id": "TRN-61bbc184-d2f4-4814-95e7-18a032df159a",
                    "posted": 1749568631,
                    "amount": "-14.59",
                    "description": "WWW.HOSTELWORLD.COM",
                    "payee": "Hostelworld.com",
                    "memo": "",
                    "transacted_at": 1749211200
                },
                {
                    "id": "TRN-a26e8689-5d37-434d-8709-7591ca78a118",
                    "posted": 1749407706,
                    "amount": "-307.40",
                    "description": "CL *Chase Travel",
                    "payee": "Chase Travel",
                    "memo": "",
                    "transacted_at": 1749163038
                },
                {
                    "id": "TRN-207405c4-9de1-4875-9b69-1e02c2543f51",
                    "posted": 1749407705,
                    "amount": "-10.61",
                    "description": "ADOBE  *800-833-6687",
                    "payee": "Adobe",
                    "memo": "",
                    "transacted_at": 1749122309
                },
                {
                    "id": "TRN-9e8238a1-6915-4d98-8d50-15d3e25ea6b4",
                    "posted": 1749134685,
                    "amount": "-52.66",
                    "description": "SHELL OIL 12840819002",
                    "payee": "Shell",
                    "memo": "",
                    "transacted_at": 1748983722
                },
                {
                    "id": "TRN-97b1c335-b57c-4043-897a-4f04dcf8ac78",
                    "posted": 1748016167,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1747935561
                },
                {
                    "id": "TRN-58ede10a-42a6-408a-b667-3ce65e5a4d24",
                    "posted": 1748016168,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1747915200
                },
                {
                    "id": "TRN-11d3bec9-ee47-4c21-9a38-95e088762729",
                    "posted": 1747870083,
                    "amount": "565.16",
                    "description": "AUTOMATIC PAYMENT - THANK",
                    "payee": "Automatic Payment",
                    "memo": "",
                    "transacted_at": 1747828800
                },
                {
                    "id": "TRN-d9b27f1c-e88f-48f2-b29c-c21a2f78127c",
                    "posted": 1747590505,
                    "amount": "-1.70",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1747434161
                },
                {
                    "id": "TRN-2d1e9ba8-9437-4a5f-acf3-b7e6dfb277ca",
                    "posted": 1747590510,
                    "amount": "-1.70",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1747434141
                },
                {
                    "id": "TRN-d413b8ce-6e72-4e36-812f-29f40d5e691e",
                    "posted": 1747590511,
                    "amount": "-1.70",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1747429458
                },
                {
                    "id": "TRN-db99304f-a67d-4a41-bd49-a63ae58d098e",
                    "posted": 1747590507,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1747415338
                },
                {
                    "id": "TRN-d0020ed2-4a7f-48da-8af2-aedbc6483eb2",
                    "posted": 1747590508,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1747415318
                },
                {
                    "id": "TRN-8d78f1f3-ffbc-41f6-956a-6d2b5709793d",
                    "posted": 1747590506,
                    "amount": "-1.14",
                    "description": "BACKBLAZE INC",
                    "payee": "Backblaze",
                    "memo": "",
                    "transacted_at": 1747394379
                },
                {
                    "id": "TRN-45d185b9-cf67-498c-8ee5-9bf02f960cc8",
                    "posted": 1747590509,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1747392359
                },
                {
                    "id": "TRN-7c3fbbe0-f6d8-449b-9ace-d146d000654a",
                    "posted": 1747230904,
                    "amount": "-27.00",
                    "description": "SEAPORT HOTEL",
                    "payee": "Seaport Hotel",
                    "memo": "",
                    "transacted_at": 1747156936
                },
                {
                    "id": "TRN-91560017-0f55-419a-aa17-9f5a5ff6488d",
                    "posted": 1746542713,
                    "amount": "-10.61",
                    "description": "ADOBE  *800-833-6687",
                    "payee": "Adobe",
                    "memo": "",
                    "transacted_at": 1746446400
                },
                {
                    "id": "TRN-3e18e226-ce5a-497d-a2fa-8bf6c3c389a5",
                    "posted": 1746142948,
                    "amount": "-95.00",
                    "description": "ANNUAL MEMBERSHIP FEE",
                    "payee": "Annual Membership Fee",
                    "memo": "",
                    "transacted_at": 1746100800
                },
                {
                    "id": "TRN-281bfb20-3ec6-441c-9a66-348513fbe587",
                    "posted": 1746025348,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1745949927
                },
                {
                    "id": "TRN-225ca463-8c66-4149-a7e8-210fd56a8796",
                    "posted": 1746025350,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1745928000
                },
                {
                    "id": "TRN-2298e9c3-bf5a-4589-a664-2607b86035e8",
                    "posted": 1746025349,
                    "amount": "-262.44",
                    "description": "RAY-BAN.COM",
                    "payee": "Ray-Ban",
                    "memo": "",
                    "transacted_at": 1745678560
                },
                {
                    "id": "TRN-47ed7182-71ba-4a1a-a6dd-42d07aa90cbb",
                    "posted": 1745772940,
                    "amount": "-132.50",
                    "description": "Uniqlo USA LLC",
                    "payee": "UNIQLO",
                    "memo": "",
                    "transacted_at": 1745582400
                },
                {
                    "id": "TRN-e8e4e55f-980d-435c-bd94-4f94464edd19",
                    "posted": 1745419995,
                    "amount": "-68.11",
                    "description": "ALLSTON IRVING",
                    "payee": "Allston Irving",
                    "memo": "",
                    "transacted_at": 1745354200
                },
                {
                    "id": "TRN-280d839b-aafc-43da-aec2-66b2b81b8ae6",
                    "posted": 1745236800,
                    "amount": "112.25",
                    "description": "AUTOMATIC PAYMENT - THANK",
                    "payee": "Automatic Payment",
                    "memo": "",
                    "transacted_at": 1745236800
                },
                {
                    "id": "TRN-a59baa27-f429-45c5-9890-f5aae88ca4ac",
                    "posted": 1745331361,
                    "amount": "-128.73",
                    "description": "STOP & SHOP 2489",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1745258497
                },
                {
                    "id": "TRN-ecdfa7c5-093e-4bb9-b0f0-3bcb6233a02d",
                    "posted": 1745170802,
                    "amount": "-11.43",
                    "description": "TST* NIGHT SHIFT EVERETT",
                    "payee": "Night Shift Everett",
                    "memo": "",
                    "transacted_at": 1745067836
                },
                {
                    "id": "TRN-57cd83f3-f2a3-4c0f-92f9-22160876e957",
                    "posted": 1744901414,
                    "amount": "-0.94",
                    "description": "BACKBLAZE INC",
                    "payee": "Backblaze",
                    "memo": "",
                    "transacted_at": 1744798364
                },
                {
                    "id": "TRN-6fb0382e-eb3e-494a-b91f-7f9fab265b7d",
                    "posted": 1744813324,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1744739773
                },
                {
                    "id": "TRN-b1a77063-1b5c-4f6f-8cdc-a43cc5ab6bfe",
                    "posted": 1744813325,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1744718400
                },
                {
                    "id": "TRN-0afd72db-5daa-4377-9fa1-b884aa987c18",
                    "posted": 1744569692,
                    "amount": "-24.08",
                    "description": "PRESSEDCAFE",
                    "payee": "Pressedcafe",
                    "memo": "",
                    "transacted_at": 1744463483
                },
                {
                    "id": "TRN-67ffb326-c8e9-4ed9-a625-6db916e02851",
                    "posted": 1744210072,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1744133033
                },
                {
                    "id": "TRN-4ef77076-5730-4218-a119-f95a7b0073c2",
                    "posted": 1744210073,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1744113600
                },
                {
                    "id": "TRN-cf56a3b6-c4e7-4343-a988-fdc4151c5933",
                    "posted": 1744210074,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1744113600
                },
                {
                    "id": "TRN-76531884-133e-4ca9-9ec3-f420be210e61",
                    "posted": 1744035735,
                    "amount": "-36.00",
                    "description": "NEBULA SUBSCRIPTION",
                    "payee": "Nebula Subscription",
                    "memo": "",
                    "transacted_at": 1743977603
                },
                {
                    "id": "TRN-0528a3d1-e0bc-42ef-ab85-9e8f4c40c6e9",
                    "posted": 1744035736,
                    "amount": "-215.69",
                    "description": "INTUIT *TURBOTAX",
                    "payee": "TurboTax",
                    "memo": "",
                    "transacted_at": 1743963517
                },
                {
                    "id": "TRN-cd5a67d0-6637-4198-b7ba-280f19e858e1",
                    "posted": 1743963393,
                    "amount": "-10.61",
                    "description": "ADOBE  *800-833-6687",
                    "payee": "Adobe",
                    "memo": "",
                    "transacted_at": 1743861811
                },
                {
                    "id": "TRN-43dd3248-4ed5-459e-bd01-a023c9674d2b",
                    "posted": 1743780409,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1743703792
                },
                {
                    "id": "TRN-25b736ae-ec44-4594-aad1-6d53872b88b9",
                    "posted": 1743780410,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1743681600
                },
                {
                    "id": "TRN-997677e8-1f33-4d05-adc2-a8cbf070be65",
                    "posted": 1743611434,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1743532088
                },
                {
                    "id": "TRN-3cbc073c-b991-4709-ab66-226f2a7035fa",
                    "posted": 1743359594,
                    "amount": "-24.08",
                    "description": "PRESSEDCAFE",
                    "payee": "Pressedcafe",
                    "memo": "",
                    "transacted_at": 1743251630
                },
                {
                    "id": "TRN-ce1cf3ea-570c-4f9e-936f-38b8c8134d84",
                    "posted": 1743171454,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1743097367
                },
                {
                    "id": "TRN-5624e98b-0da3-4d89-b0a4-72ed396e86c2",
                    "posted": 1742999811,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1742925753
                },
                {
                    "id": "TRN-7a02d0f3-4293-4f89-bcc3-9e93c043077d",
                    "posted": 1742999812,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1742904000
                },
                {
                    "id": "TRN-cb133151-ab00-4f53-97a7-5e584b24179e",
                    "posted": 1742558400,
                    "amount": "274.18",
                    "description": "AUTOMATIC PAYMENT - THANK",
                    "payee": "Automatic Payment",
                    "memo": "",
                    "transacted_at": 1742558400
                },
                {
                    "id": "TRN-ee0ef9d8-f11e-4396-8130-4159e67d7707",
                    "posted": 1742567873,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1742492531
                },
                {
                    "id": "TRN-b4775417-0ed2-4193-9d49-868a33416b59",
                    "posted": 1742567874,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1742472000
                },
                {
                    "id": "TRN-a8e43523-88b3-46ed-937e-0daf5f8b6920",
                    "posted": 1742390184,
                    "amount": "-2.40",
                    "description": "MBTA-550010422206-4653",
                    "payee": "Mbta",
                    "memo": "",
                    "transacted_at": 1742299200
                },
                {
                    "id": "TRN-68a74ee5-2c54-4bba-99de-ccfb240a1fda",
                    "posted": 1742479452,
                    "amount": "-2.40",
                    "description": "COMMUTER RAIL SOUTH",
                    "payee": "Commuter Rail South",
                    "memo": "",
                    "transacted_at": 1742299200
                }
            ],
            "holdings": []
        },
        {
            "org": {
                "domain": "card.apple.com",
                "name": "Apple Card (Updated Monthly)",
                "sfin-url": "https://beta-bridge.simplefin.org/simplefin",
                "url": "https://card.apple.com/",
                "id": "card.apple.com"
            },
            "id": "ACT-f09dfb0f-a86e-40bd-a100-0c049acb073e",
            "name": "Ethan",
            "currency": "USD",
            "balance": "-1452.49",
            "available-balance": "0.00",
            "balance-date": 1752602323,
            "transactions": [
                {
                    "id": "TRN-055e68c3-74fc-4cbb-89ae-a575b937deb7",
                    "posted": 1748692800,
                    "amount": "500.95",
                    "description": "ACH Deposit Internet transfer from account ending in 0913",
                    "payee": "Internet Transfer",
                    "memo": "",
                    "transacted_at": 1748692800
                },
                {
                    "id": "TRN-21acc46b-5970-44f2-b567-61349fd7b420",
                    "posted": 1748606400,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1748606400
                },
                {
                    "id": "TRN-aafbbd4f-ae7e-4e9f-aac1-c3642fe94216",
                    "posted": 1748347200,
                    "amount": "-4.98",
                    "description": "ALLSTON IRVING 434 CAMBRIDGE ST ALLSTON 02134 MA USA",
                    "payee": "Allston Irving Cambridge St",
                    "memo": "",
                    "transacted_at": 1748347200
                },
                {
                    "id": "TRN-aca3d7b8-8591-4269-a2b5-3155fc57d2be",
                    "posted": 1748347200,
                    "amount": "-28.00",
                    "description": "ALYX SOUTH GARAGE 131 SEAPORT BLVD BOSTON 02210 MA USA",
                    "payee": "Alyx South Garage Seaport Boston",
                    "memo": "",
                    "transacted_at": 1748347200
                },
                {
                    "id": "TRN-6194df8c-3aeb-4384-92f9-5205e8159162",
                    "posted": 1748347200,
                    "amount": "-19.19",
                    "description": "TST* ACEITUNA - SEAPOR57 BOSTON WHARF RD BOSTON 02210 MA USA",
                    "payee": "Aceituna Seapor Boston Wharf",
                    "memo": "",
                    "transacted_at": 1748347200
                },
                {
                    "id": "TRN-a7231dd2-4638-4f8d-b69c-63e0651d7abb",
                    "posted": 1748260800,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1748260800
                },
                {
                    "id": "TRN-0dacff0a-a9e7-4db4-8311-524963ad1bbd",
                    "posted": 1747915200,
                    "amount": "-3.30",
                    "description": "DUNKIN #350304 Q35 700 ATLANTIC AVE BOSTON 02111 MA USA",
                    "payee": "Dunkin'",
                    "memo": "",
                    "transacted_at": 1747915200
                },
                {
                    "id": "TRN-dc6ad503-a390-4eeb-ad02-235b6efcbd7a",
                    "posted": 1747915200,
                    "amount": "-19.72",
                    "description": "TST* ACEITUNA - SEAPOR57 BOSTON WHARF RD BOSTON 02210 MA USA",
                    "payee": "Aceituna Seapor Boston Wharf",
                    "memo": "",
                    "transacted_at": 1747915200
                },
                {
                    "id": "TRN-37cdef45-383a-42e3-936c-4631b1a3a8e3",
                    "posted": 1747828800,
                    "amount": "-148.64",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1747828800
                },
                {
                    "id": "TRN-38362141-cb0d-4d26-85de-9bad30205834",
                    "posted": 1747742400,
                    "amount": "-28.00",
                    "description": "SOUTH GARAGE 135 SEAPORT BLVD BOSTON 02210 MA USA",
                    "payee": "South Garage Seaport Boston",
                    "memo": "",
                    "transacted_at": 1747742400
                },
                {
                    "id": "TRN-09841fbf-7f22-42cf-bea2-562b9d8acf0f",
                    "posted": 1747742400,
                    "amount": "-19.72",
                    "description": "TST* ACEITUNA - SEAPOR57 BOSTON WHARF RD BOSTON 02210 MA USA",
                    "payee": "Aceituna Seapor Boston Wharf",
                    "memo": "",
                    "transacted_at": 1747742400
                },
                {
                    "id": "TRN-1370ac5b-23d3-4efc-8c1b-55325a773ff6",
                    "posted": 1747742400,
                    "amount": "-10.00",
                    "description": "E-ZPASS MA 680 WINTER ST WALTHAM 02451 MA USA",
                    "payee": "E-ZPass",
                    "memo": "",
                    "transacted_at": 1747742400
                },
                {
                    "id": "TRN-369ece67-5c37-48a5-b6de-e86ad0cbf65a",
                    "posted": 1747656000,
                    "amount": "-13.89",
                    "description": "KFC E685019 30 N BEACON STREET ALLSTON 02134 MA USA",
                    "payee": "KFC",
                    "memo": "",
                    "transacted_at": 1747656000
                },
                {
                    "id": "TRN-cf89e412-a9eb-42ca-be32-d975e561a68f",
                    "posted": 1747569600,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1747569600
                },
                {
                    "id": "TRN-ebe1bfb1-5a00-49dc-b095-3fece6e958a9",
                    "posted": 1747483200,
                    "amount": "-62.49",
                    "description": "CIRCLE K 07241 4A DOVER RD DURHAM 03824 NH USA",
                    "payee": "Circle K",
                    "memo": "",
                    "transacted_at": 1747483200
                },
                {
                    "id": "TRN-9d199316-044c-487d-9c36-e202bd8a9780",
                    "posted": 1747483200,
                    "amount": "-2.89",
                    "description": "CIRCLE K 07241 4A DOVER RD DURHAM 03824 NH USA",
                    "payee": "Circle K",
                    "memo": "",
                    "transacted_at": 1747483200
                },
                {
                    "id": "TRN-159da721-2168-41e3-97e1-c9e8bc468076",
                    "posted": 1747396800,
                    "amount": "-5.53",
                    "description": "7-ELEVEN 37367 509 CAMBRIDGE STREET ALLSTON 02134 MA USA",
                    "payee": "7-Eleven",
                    "memo": "",
                    "transacted_at": 1747396800
                },
                {
                    "id": "TRN-1a78d814-0948-4114-86e6-47dffa485ba1",
                    "posted": 1747396800,
                    "amount": "-14.38",
                    "description": "FRANK ANTHONYS 9 FAN PIER BLVD BOSTON 02210 MA USA",
                    "payee": "Frank Anthonys Fan Pier Boston",
                    "memo": "",
                    "transacted_at": 1747396800
                },
                {
                    "id": "TRN-593f654b-96bb-499f-99d8-8e9fd8b8070c",
                    "posted": 1747310400,
                    "amount": "-27.00",
                    "description": "SEAPORT HOTEL ONE SEAPORT LN BOSTON 02210 MA USA",
                    "payee": "Seaport Hotel One Ln Boston",
                    "memo": "",
                    "transacted_at": 1747310400
                },
                {
                    "id": "TRN-6b2e4a7e-3bc3-4c8b-a426-029672057b7c",
                    "posted": 1747310400,
                    "amount": "-17.76",
                    "description": "CHIPOTLE 2491 51 BOSTON WHARF RD BOSTON 02110 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1747310400
                },
                {
                    "id": "TRN-71068f98-93ce-4c9b-9c5a-393f983d269b",
                    "posted": 1747224000,
                    "amount": "-13.89",
                    "description": "KFC E685019 30 N BEACON STREET ALLSTON 02134 MA USA",
                    "payee": "KFC",
                    "memo": "",
                    "transacted_at": 1747224000
                },
                {
                    "id": "TRN-59d2a3c1-8878-47e5-81f7-90ba98835b87",
                    "posted": 1747137600,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1747137600
                },
                {
                    "id": "TRN-bd99e1ab-5b92-40f1-8bef-8740f054c968",
                    "posted": 1747137600,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1747137600
                },
                {
                    "id": "TRN-22fbfcef-c376-468e-b44b-237b2ccc0a1e",
                    "posted": 1746964800,
                    "amount": "-132.96",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1746964800
                },
                {
                    "id": "TRN-cb6f3de6-86e1-425d-9f0d-71e12aa8b0e0",
                    "posted": 1746964800,
                    "amount": "-21.24",
                    "description": "STOP & SHOP 0088 337 GREAT ROAD BEDFORD 01730 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1746964800
                },
                {
                    "id": "TRN-4c21fe03-e886-4794-8388-dca8e1a91e10",
                    "posted": 1746964800,
                    "amount": "-42.07",
                    "description": "SQ *ARTS SPECIALTIES 8 Lowell st Carlisle 01741 MA USA",
                    "payee": "Arts Specialties 8 Lowell St Carlisle",
                    "memo": "",
                    "transacted_at": 1746964800
                },
                {
                    "id": "TRN-c532dfd3-86d8-4b8c-82ae-a4cc29bc7f7b",
                    "posted": 1746878400,
                    "amount": "-14.21",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1746878400
                },
                {
                    "id": "TRN-6661759d-5732-446a-9dfe-a7d5294ae134",
                    "posted": 1746792000,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1746792000
                },
                {
                    "id": "TRN-58c9b857-4894-4622-a01e-bdd83ef4d4c7",
                    "posted": 1746792000,
                    "amount": "-76.49",
                    "description": "APPLE.COM/BILL ONE APPLE PARK WAY 866-712-7753 95014 CA USA",
                    "payee": "Apple",
                    "memo": "",
                    "transacted_at": 1746792000
                },
                {
                    "id": "TRN-552c18d7-97b6-43ce-a482-aaf292b50fb4",
                    "posted": 1746705600,
                    "amount": "-17.07",
                    "description": "FRANK ANTHONYS 9 FAN PIER BLVD BOSTON 02210 MA USA",
                    "payee": "Frank Anthonys Fan Pier Boston",
                    "memo": "",
                    "transacted_at": 1746705600
                },
                {
                    "id": "TRN-740e6ecd-7968-4eb6-a3b8-29a9088a1f45",
                    "posted": 1746532800,
                    "amount": "-40.34",
                    "description": "CVS/PHARMACY #05382 181 BRIGHTON AVE ALLSTON 02134 MA USA",
                    "payee": "CVS",
                    "memo": "",
                    "transacted_at": 1746532800
                },
                {
                    "id": "TRN-7880b944-2b4a-438c-a2e8-24097a29a029",
                    "posted": 1746532800,
                    "amount": "-42.00",
                    "description": "101 Seaport Garage 343CONGRESS ST STE3300 BOSTON 02210 MA USA",
                    "payee": "Seaport Garage Congress St Ste Boston",
                    "memo": "",
                    "transacted_at": 1746532800
                },
                {
                    "id": "TRN-cff621bd-468b-48c2-bcb3-980509570db6",
                    "posted": 1746532800,
                    "amount": "-19.19",
                    "description": "TST* ACEITUNA - SEAPOR57 BOSTON WHARF RD BOSTON 02210 MA USA",
                    "payee": "Aceituna Seapor Boston Wharf",
                    "memo": "",
                    "transacted_at": 1746532800
                },
                {
                    "id": "TRN-fb2883bd-828f-4e6d-b85e-22c5f997123b",
                    "posted": 1746446400,
                    "amount": "-14.15",
                    "description": "JERSEY MIKES 16050 108 BOND SQ EAST WATERTOW02472 MA USA",
                    "payee": "Jersey Mike's Subs",
                    "memo": "",
                    "transacted_at": 1746446400
                },
                {
                    "id": "TRN-2619bead-3a71-4cf7-8083-b75af2d2d9b5",
                    "posted": 1746100800,
                    "amount": "-150.77",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1746100800
                },
                {
                    "id": "TRN-2edd1f60-be8b-47ed-a57b-6a252bdb437d",
                    "posted": 1746100800,
                    "amount": "-42.00",
                    "description": "101 Seaport Garage 343CONGRESS ST STE3300 BOSTON 02210 MA USA",
                    "payee": "Seaport Garage Congress St Ste Boston",
                    "memo": "",
                    "transacted_at": 1746100800
                },
                {
                    "id": "TRN-38cc4a8e-d4fb-431a-a00d-aeac75b1e3d4",
                    "posted": 1746100800,
                    "amount": "-17.38",
                    "description": "FRANK ANTHONYS 9 FAN PIER BLVD BOSTON 02210 MA USA",
                    "payee": "Frank Anthonys Fan Pier Boston",
                    "memo": "",
                    "transacted_at": 1746100800
                },
                {
                    "id": "TRN-c73649de-ce91-448e-87f4-f9b6326ab21e",
                    "posted": 1746014400,
                    "amount": "889.82",
                    "description": "ACH Deposit Internet transfer from account ending in 0913",
                    "payee": "Internet Transfer",
                    "memo": "",
                    "transacted_at": 1746014400
                },
                {
                    "id": "TRN-422cce92-d27a-42cd-b984-3fce2048c768",
                    "posted": 1746014400,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1746014400
                },
                {
                    "id": "TRN-bf67bb22-6f84-4f08-aca2-72adc79abef1",
                    "posted": 1745928000,
                    "amount": "-17.84",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1745928000
                },
                {
                    "id": "TRN-ff983864-ded0-4e97-9aaf-2ffaf23656d9",
                    "posted": 1745928000,
                    "amount": "-17.71",
                    "description": "CHIPOTLE 2491 51 BOSTON WHARF RD BOSTON 02110 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1745928000
                },
                {
                    "id": "TRN-c303db9a-81cb-4219-8438-6a709d80fb10",
                    "posted": 1745496000,
                    "amount": "-17.07",
                    "description": "FRANK ANTHONYS 9 FAN PIER BLVD BOSTON 02210 MA USA",
                    "payee": "Frank Anthonys Fan Pier Boston",
                    "memo": "",
                    "transacted_at": 1745496000
                },
                {
                    "id": "TRN-d43f37ff-9e7c-4512-8c27-149a187053a6",
                    "posted": 1745409600,
                    "amount": "-17.84",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1745409600
                },
                {
                    "id": "TRN-1061e77b-74e4-4057-8a4c-f2449a9ba63f",
                    "posted": 1745323200,
                    "amount": "-5.08",
                    "description": "ALLSTON IRVING 434 CAMBRIDGE ST ALLSTON 02134 MA USA",
                    "payee": "Allston Irving Cambridge St",
                    "memo": "",
                    "transacted_at": 1745323200
                },
                {
                    "id": "TRN-32590ee0-99cc-4f90-a9e7-46ac470e568a",
                    "posted": 1745150400,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1745150400
                },
                {
                    "id": "TRN-16b9f74a-6be8-48e4-852a-2f0dfe5f1e86",
                    "posted": 1745064000,
                    "amount": "-3.99",
                    "description": "7-ELEVEN 37367 509 CAMBRIDGE STREET ALLSTON 02134 MA USA",
                    "payee": "7-Eleven",
                    "memo": "",
                    "transacted_at": 1745064000
                },
                {
                    "id": "TRN-f50b361d-d4c1-4244-829e-41dbaf39d350",
                    "posted": 1745064000,
                    "amount": "-2.01",
                    "description": "DUNKIN #341871 Q35 509 CAMBRIDGE ST ALLSTON 02134 MA USA",
                    "payee": "Dunkin'",
                    "memo": "",
                    "transacted_at": 1745064000
                },
                {
                    "id": "TRN-2d91d2f1-6ee4-4b92-a843-14e7fb984329",
                    "posted": 1744977600,
                    "amount": "-13.18",
                    "description": "CVS/PHARMACY #03890 207 MARKET ST BRIGHTON 02135 MA USA",
                    "payee": "CVS",
                    "memo": "",
                    "transacted_at": 1744977600
                },
                {
                    "id": "TRN-e0c0efb5-2d2b-4c29-94e5-846ebc5450b3",
                    "posted": 1744977600,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1744977600
                },
                {
                    "id": "TRN-2dbbff63-c3e9-412d-a5b9-0393130f3d53",
                    "posted": 1744891200,
                    "amount": "-17.84",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1744891200
                },
                {
                    "id": "TRN-c2b25302-8f29-4417-8880-b2aad3354117",
                    "posted": 1744891200,
                    "amount": "-2.02",
                    "description": "EVERYDAY 11112001 121 SEAPORT BLVD BOSTON 02210 MA USA",
                    "payee": "Everyday Seaport Boston",
                    "memo": "",
                    "transacted_at": 1744891200
                },
                {
                    "id": "TRN-5afa7e7a-0fe1-4256-a4e9-14eb40361a49",
                    "posted": 1744718400,
                    "amount": "-4.20",
                    "description": "STARBUCKS 700 ATLANTIC AVE BROOKLYN 11217-2106NY USA",
                    "payee": "Starbucks",
                    "memo": "",
                    "transacted_at": 1744718400
                },
                {
                    "id": "TRN-38371456-1245-4996-a6e7-99e6a347e7f2",
                    "posted": 1744545600,
                    "amount": "-25.50",
                    "description": "THE HOME DEPOT #2602 615 ARSENAL STREET WATERTOWN 024720000 MA USA",
                    "payee": "The Home Depot",
                    "memo": "",
                    "transacted_at": 1744545600
                },
                {
                    "id": "TRN-19661bd1-7453-467c-9bfd-927023dce928",
                    "posted": 1744372800,
                    "amount": "-0.22",
                    "description": "Daily Cash Adjustment",
                    "payee": "Daily Cash Adjustment",
                    "memo": "",
                    "transacted_at": 1744372800
                },
                {
                    "id": "TRN-658b1859-b27d-44cf-b83a-6cae4f55f918",
                    "posted": 1744372800,
                    "amount": "-11.14",
                    "description": "WALGREENS #11797 465 CAMBRIDGE ST ALLSTON 02134 MA USA",
                    "payee": "Walgreens",
                    "memo": "",
                    "transacted_at": 1744372800
                },
                {
                    "id": "TRN-8728892e-1f4d-4ce3-a52b-a00479ca1fa7",
                    "posted": 1744286400,
                    "amount": "-129.00",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1744286400
                },
                {
                    "id": "TRN-f85dccec-d956-4be3-959f-3ea975aac634",
                    "posted": 1744286400,
                    "amount": "-19.53",
                    "description": "CHIPOTLE 3333 455 ARSENAL ST WATERTOWN 02472 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1744286400
                },
                {
                    "id": "TRN-8c849cf6-2a22-4cb9-b954-f7a282130a53",
                    "posted": 1744200000,
                    "amount": "-13.89",
                    "description": "KFC E685019 30 N BEACON STREET ALLSTON 02134 MA USA",
                    "payee": "KFC",
                    "memo": "",
                    "transacted_at": 1744200000
                },
                {
                    "id": "TRN-6a4b7ba0-7e98-436d-ab1b-492eaf0c1582",
                    "posted": 1743940800,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1743940800
                },
                {
                    "id": "TRN-b0102ac7-5c1a-4bc9-a903-18b3e80fcbf9",
                    "posted": 1743768000,
                    "amount": "-17.84",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1743768000
                },
                {
                    "id": "TRN-0f40a334-f2b8-4a19-8f8d-2d8b305f6a03",
                    "posted": 1743681600,
                    "amount": "-17.07",
                    "description": "FRANK ANTHONYS 9 FAN PIER BLVD BOSTON 02210 MA USA",
                    "payee": "Frank Anthonys Fan Pier Boston",
                    "memo": "",
                    "transacted_at": 1743681600
                },
                {
                    "id": "TRN-0661f119-d844-497e-a384-f7abdfc0deff",
                    "posted": 1743595200,
                    "amount": "-19.53",
                    "description": "CHIPOTLE 3333 455 ARSENAL ST WATERTOWN 02472 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1743595200
                },
                {
                    "id": "TRN-d84a0a7c-0843-4a51-a3a2-e66172eb8155",
                    "posted": 1743508800,
                    "amount": "-36.73",
                    "description": "TRADER JOE S #566 44 THOMSON PL BOSTON 02210 MA USA",
                    "payee": "Trader Joe's",
                    "memo": "",
                    "transacted_at": 1743508800
                },
                {
                    "id": "TRN-7238b369-d29a-42d2-b158-ce457aef69bb",
                    "posted": 1743508800,
                    "amount": "-17.07",
                    "description": "FRANK ANTHONYS 9 FAN PIER BLVD BOSTON 02210 MA USA",
                    "payee": "Frank Anthonys Fan Pier Boston",
                    "memo": "",
                    "transacted_at": 1743508800
                },
                {
                    "id": "TRN-1a6861de-5033-4935-83d6-1825a3dbba76",
                    "posted": 1743422400,
                    "amount": "315.57",
                    "description": "ACH Deposit Internet transfer from account ending in 4019",
                    "payee": "Internet Transfer",
                    "memo": "",
                    "transacted_at": 1743422400
                },
                {
                    "id": "TRN-6c9c764b-9a4c-48bf-9c7d-3ae7d314a4da",
                    "posted": 1743076800,
                    "amount": "-8.55",
                    "description": "AUNTIE ANNES MA-110 S STATION 700 ATLANTIC A BOSTON 02110 MA USA",
                    "payee": "Auntie Anne's",
                    "memo": "",
                    "transacted_at": 1743076800
                },
                {
                    "id": "TRN-a7d3b121-0221-40f7-9ef6-e921a2b7c947",
                    "posted": 1743076800,
                    "amount": "-3.25",
                    "description": "EVERYDAY 11112001 121 SEAPORT BLVD BOSTON 02210 MA USA",
                    "payee": "Everyday Seaport Boston",
                    "memo": "",
                    "transacted_at": 1743076800
                },
                {
                    "id": "TRN-415799ad-4e46-4c71-87af-b9d3fc9fee42",
                    "posted": 1743076800,
                    "amount": "-17.07",
                    "description": "FRANK ANTHONYS 9 FAN PIER BLVD BOSTON 02210 MA USA",
                    "payee": "Frank Anthonys Fan Pier Boston",
                    "memo": "",
                    "transacted_at": 1743076800
                },
                {
                    "id": "TRN-3eeb94f9-ad80-4fac-bbf3-ea8ebe6083db",
                    "posted": 1743076800,
                    "amount": "-2.40",
                    "description": "MBTA-550011593708-682518 TREMONT ST STE100 BOSTON 02116 MA USA",
                    "payee": "Mbta Tremont St Ste Boston",
                    "memo": "",
                    "transacted_at": 1743076800
                },
                {
                    "id": "TRN-3e4a0856-93f6-47e7-9a23-72fb5969493b",
                    "posted": 1742904000,
                    "amount": "-137.01",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1742904000
                },
                {
                    "id": "TRN-7ce09671-8fab-4d9e-8c8d-15352a4bcc54",
                    "posted": 1742904000,
                    "amount": "-19.19",
                    "description": "TST* ACEITUNA - SEAPOR57 BOSTON WHARF RD BOSTON 02210 MA USA",
                    "payee": "Aceituna Seapor Boston Wharf",
                    "memo": "",
                    "transacted_at": 1742904000
                },
                {
                    "id": "TRN-116037f3-c579-4c8b-93f8-846cd1b8d701",
                    "posted": 1742731200,
                    "amount": "-32.77",
                    "description": "FIVE GUYS NH 1826 ECO120 LACONIA RD STE 150 TILTON 03276 NH USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1742731200
                },
                {
                    "id": "TRN-26bc5169-ca5e-459d-b236-7c7c554ada43",
                    "posted": 1742731200,
                    "amount": "-13.00",
                    "description": "DUNKIN #330456 Q35 28 WINN ST BURLINGTON 01803 MA USA",
                    "payee": "Dunkin'",
                    "memo": "",
                    "transacted_at": 1742731200
                },
                {
                    "id": "TRN-432fbb5b-beab-4d87-b44d-e277a73cf75b",
                    "posted": 1742644800,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1742644800
                },
                {
                    "id": "TRN-64d61d4f-17d3-4200-958f-9f10ed6185d9",
                    "posted": 1742558400,
                    "amount": "-64.14",
                    "description": "NOURIA STORE 1172 198 WESTERN AVE ALLSTON 02134 MA USA",
                    "payee": "Nouria Store Western Ave Allston",
                    "memo": "",
                    "transacted_at": 1742558400
                },
                {
                    "id": "TRN-5bcf4175-42b9-4362-b82f-37685d84a641",
                    "posted": 1742472000,
                    "amount": "-2.24",
                    "description": "DUNKIN #350304 Q35 700 ATLANTIC AVE BOSTON 02111 MA USA",
                    "payee": "Dunkin'",
                    "memo": "",
                    "transacted_at": 1742472000
                },
                {
                    "id": "TRN-ac020924-ec46-4994-834d-5c02bda80db1",
                    "posted": 1742472000,
                    "amount": "-17.28",
                    "description": "FRANK ANTHONYS 9 FAN PIER BLVD BOSTON 02210 MA USA",
                    "payee": "Frank Anthonys Fan Pier Boston",
                    "memo": "",
                    "transacted_at": 1742472000
                },
                {
                    "id": "TRN-625bc3b2-197e-4c84-b379-2bbf8438be76",
                    "posted": 1742385600,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1742385600
                },
                {
                    "id": "TRN-c2670eb5-a537-40fd-8e6f-4268d7ee9762",
                    "posted": 1742385600,
                    "amount": "-59.99",
                    "description": "OTT* DROPOUT 2012 Hyperion Avenue LOS ANGELES 90027 CA USA",
                    "payee": "Ott Dropout Hyperion Avenue",
                    "memo": "",
                    "transacted_at": 1742385600
                },
                {
                    "id": "TRN-b5bb9dbd-15da-494c-82c7-1101fb3f5122",
                    "posted": 1742299200,
                    "amount": "-13.57",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1742299200
                },
                {
                    "id": "TRN-387d873f-0ede-4944-9285-84a26d078db6",
                    "posted": 1742299200,
                    "amount": "-17.07",
                    "description": "FRANK ANTHONYS 9 FAN PIER BLVD BOSTON 02210 MA USA",
                    "payee": "Frank Anthonys Fan Pier Boston",
                    "memo": "",
                    "transacted_at": 1742299200
                },
                {
                    "id": "TRN-a38d3e7a-8c8d-4c18-8ac9-b5d9f8535b1c",
                    "posted": 1741867200,
                    "amount": "-17.71",
                    "description": "CHIPOTLE 2491 51 BOSTON WHARF RD BOSTON 02110 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1741867200
                },
                {
                    "id": "TRN-79fbe609-4d8d-4ccd-b185-7aa37e7295c1",
                    "posted": 1741780800,
                    "amount": "-117.17",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1741780800
                },
                {
                    "id": "TRN-4328f35f-601d-4ddc-8783-e2f4c3de629f",
                    "posted": 1741694400,
                    "amount": "-17.20",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1741694400
                },
                {
                    "id": "TRN-e51ff5fe-2bf3-4129-9199-5d47e7f8ef71",
                    "posted": 1741694400,
                    "amount": "-19.19",
                    "description": "TST* ACEITUNA - SEAPOR57 BOSTON WHARF RD BOSTON 02210 MA USA",
                    "payee": "Aceituna Seapor Boston Wharf",
                    "memo": "",
                    "transacted_at": 1741694400
                },
                {
                    "id": "TRN-1def5b37-6886-4d61-ad5a-2ed368f44720",
                    "posted": 1741608000,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1741608000
                },
                {
                    "id": "TRN-97edf997-040a-482e-b066-9fd0f47ce843",
                    "posted": 1741608000,
                    "amount": "173.00",
                    "description": "ACH Deposit Internet transfer from account ending in 4019",
                    "payee": "Internet Transfer",
                    "memo": "",
                    "transacted_at": 1741608000
                },
                {
                    "id": "TRN-a84e734d-b59b-4393-8be9-109ec382f506",
                    "posted": 1741435200,
                    "amount": "-13.57",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1741435200
                },
                {
                    "id": "TRN-4b3f102d-a8bc-44ad-abdf-f1b555be4c47",
                    "posted": 1741435200,
                    "amount": "-19.95",
                    "description": "CVS/PHARMACY #05382 181 BRIGHTON AVE ALLSTON 02134 MA USA",
                    "payee": "CVS",
                    "memo": "",
                    "transacted_at": 1741435200
                },
                {
                    "id": "TRN-7925719a-f13d-4b76-9eac-f87106439971",
                    "posted": 1741348800,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1741348800
                },
                {
                    "id": "TRN-28bf9d44-5152-4225-857c-df0c066be52e",
                    "posted": 1741262400,
                    "amount": "-15.52",
                    "description": "CHIPOTLE 3333 455 ARSENAL ST WATERTOWN 02472 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1741262400
                },
                {
                    "id": "TRN-18fbf133-a489-4ddf-b58d-498b70e48957",
                    "posted": 1741176000,
                    "amount": "-13.89",
                    "description": "KFC E685019 30 N BEACON STREET ALLSTON 02134 MA USA",
                    "payee": "KFC",
                    "memo": "",
                    "transacted_at": 1741176000
                },
                {
                    "id": "TRN-84e38287-e8c9-463f-a8c7-63ffc5408531",
                    "posted": 1741089600,
                    "amount": "-13.57",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1741089600
                },
                {
                    "id": "TRN-74cebad1-1508-4372-aa23-25a7c835502c",
                    "posted": 1741003200,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1741003200
                },
                {
                    "id": "TRN-41c8bf1c-c32e-4507-a2df-1c173875f7d9",
                    "posted": 1740744000,
                    "amount": "-96.52",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1740744000
                },
                {
                    "id": "TRN-dd7b4f94-5f19-4251-b2b4-bfb38fba6409",
                    "posted": 1740657600,
                    "amount": "-17.20",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1740657600
                },
                {
                    "id": "TRN-b25cb0bc-2d56-4e74-9d69-9d2a6d461a18",
                    "posted": 1740657600,
                    "amount": "-17.07",
                    "description": "FRANK ANTHONYS 9 FAN PIER BLVD BOSTON 02210 MA USA",
                    "payee": "Frank Anthonys Fan Pier Boston",
                    "memo": "",
                    "transacted_at": 1740657600
                },
                {
                    "id": "TRN-fff77cea-d1e2-46fe-8677-dc9d9d287e08",
                    "posted": 1740571200,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1740571200
                },
                {
                    "id": "TRN-1a83faf7-c5d2-4283-b8b9-3378bafc992e",
                    "posted": 1740484800,
                    "amount": "-4.20",
                    "description": "STARBUCKS 700 ATLANTIC AVE BROOKLYN 11217-2106NY USA",
                    "payee": "Starbucks",
                    "memo": "",
                    "transacted_at": 1740484800
                },
                {
                    "id": "TRN-489d65f7-3381-4bcd-bfbd-cd987d98e34b",
                    "posted": 1740484800,
                    "amount": "-17.07",
                    "description": "FRANK ANTHONYS 9 FAN PIER BLVD BOSTON 02210 MA USA",
                    "payee": "Frank Anthonys Fan Pier Boston",
                    "memo": "",
                    "transacted_at": 1740484800
                },
                {
                    "id": "TRN-b1a3c1ab-fdbf-49df-8fe1-8831f47d3aa6",
                    "posted": 1740398400,
                    "amount": "-15.52",
                    "description": "CHIPOTLE 3333 455 ARSENAL ST WATERTOWN 02472 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1740398400
                },
                {
                    "id": "TRN-c39cfcf4-80fb-47d6-a312-0d4bc4d5681d",
                    "posted": 1740312000,
                    "amount": "-13.57",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1740312000
                },
                {
                    "id": "TRN-8e3e1334-9904-42fc-8464-8595cceb550f",
                    "posted": 1740225600,
                    "amount": "-10.43",
                    "description": "SQ *THE COOKIE MONSTAH76 Burlington Mall Road Burlington 01803 MA USA",
                    "payee": "The Cookie Monstah76 Burlington Mall Road Burlington",
                    "memo": "",
                    "transacted_at": 1740225600
                },
                {
                    "id": "TRN-577e9b3a-cf54-43d5-a972-b22abb3f6c8f",
                    "posted": 1740225600,
                    "amount": "-64.27",
                    "description": "CIRCLE K 07209 185 1ST NH TPKE NORTHWOOD 03261 NH USA",
                    "payee": "Circle K",
                    "memo": "",
                    "transacted_at": 1740225600
                },
                {
                    "id": "TRN-c3ae6031-ecd5-4e06-affc-a7f97bbcf34b",
                    "posted": 1740225600,
                    "amount": "-29.68",
                    "description": "5GUYS 1666 QSR 56 FORT EDDY RD CONCORD 03301 NH USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1740225600
                },
                {
                    "id": "TRN-23650455-25f4-4494-96d6-e2469d98c8d2",
                    "posted": 1740225600,
                    "amount": "-12.86",
                    "description": "DUNKIN #310156 56 CONCORD RD LEE 03861 NH USA",
                    "payee": "Dunkin'",
                    "memo": "",
                    "transacted_at": 1740225600
                },
                {
                    "id": "TRN-03e71089-e2c7-4643-b62c-d4632357a79d",
                    "posted": 1740139200,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1740139200
                },
                {
                    "id": "TRN-8860fd45-17ed-40fb-baa1-b7e32e607c62",
                    "posted": 1740052800,
                    "amount": "-3.13",
                    "description": "STARBUCKS 700 ATLANTIC AVE BROOKLYN 11217-2106NY USA",
                    "payee": "Starbucks",
                    "memo": "",
                    "transacted_at": 1740052800
                },
                {
                    "id": "TRN-b81153ba-e979-491a-bda2-b0da6964585c",
                    "posted": 1740052800,
                    "amount": "-17.76",
                    "description": "CHIPOTLE 2491 51 BOSTON WHARF RD BOSTON 02110 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1740052800
                },
                {
                    "id": "TRN-5dd5751a-fae4-48d0-87e5-bf589d60694f",
                    "posted": 1739966400,
                    "amount": "-19.53",
                    "description": "CHIPOTLE 3333 455 ARSENAL ST WATERTOWN 02472 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1739966400
                },
                {
                    "id": "TRN-ad6c5939-5a92-4caa-be3d-a003fa5b0051",
                    "posted": 1739880000,
                    "amount": "-13.57",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1739880000
                },
                {
                    "id": "TRN-366dc3a4-3d86-4ef9-bd86-7d6980b4cf8a",
                    "posted": 1739880000,
                    "amount": "-4.20",
                    "description": "STARBUCKS 700 ATLANTIC AVE BROOKLYN 11217-2106NY USA",
                    "payee": "Starbucks",
                    "memo": "",
                    "transacted_at": 1739880000
                },
                {
                    "id": "TRN-29a6a216-be99-4af5-909d-d54c02fe4b02",
                    "posted": 1739793600,
                    "amount": "-5.02",
                    "description": "McDonalds 4209 1750 SOLDIERS FLD RD BRIGHTON 02135 MA USA",
                    "payee": "McDonald's",
                    "memo": "",
                    "transacted_at": 1739793600
                },
                {
                    "id": "TRN-d73d37b5-784b-4bce-b47f-bd89b5b8b065",
                    "posted": 1739707200,
                    "amount": "-13.89",
                    "description": "KFC E685019 30 N BEACON STREET ALLSTON 02134 MA USA",
                    "payee": "KFC",
                    "memo": "",
                    "transacted_at": 1739707200
                },
                {
                    "id": "TRN-17fdc8ef-58f8-4ace-9500-0a14dd142d1b",
                    "posted": 1739620800,
                    "amount": "-11.82",
                    "description": "DUNKIN #330456 Q35 28 WINN ST BURLINGTON 01803 MA USA",
                    "payee": "Dunkin'",
                    "memo": "",
                    "transacted_at": 1739620800
                },
                {
                    "id": "TRN-6b9b1624-9d03-4c71-a325-cf0c4995ee14",
                    "posted": 1739534400,
                    "amount": "-13.57",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1739534400
                },
                {
                    "id": "TRN-787869d6-aef8-4fa2-bb69-0279049a4ffd",
                    "posted": 1739448000,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1739448000
                },
                {
                    "id": "TRN-63a89ed4-ddee-496b-9ffa-75b09288e75c",
                    "posted": 1739448000,
                    "amount": "2000.00",
                    "description": "ACH Deposit Internet transfer from account ending in 4019",
                    "payee": "Internet Transfer",
                    "memo": "",
                    "transacted_at": 1739448000
                },
                {
                    "id": "TRN-5aaad435-66c3-4bf7-89bd-9706cd40d9ad",
                    "posted": 1739361600,
                    "amount": "-13.90",
                    "description": "DAVESHOTCHICKEN 141 Needham Street NEWTON 02464 MA USA",
                    "payee": "Daveshotchicken Needham Street Newton",
                    "memo": "",
                    "transacted_at": 1739361600
                },
                {
                    "id": "TRN-e8762280-02f9-4da8-918f-f4cd87c2c1dd",
                    "posted": 1739361600,
                    "amount": "-105.34",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1739361600
                },
                {
                    "id": "TRN-4eae2952-4e8c-4364-94e7-cfff4dc1fe9d",
                    "posted": 1739275200,
                    "amount": "-8.55",
                    "description": "AUNTIE ANNES MA-110 S STATION 700 ATLANTIC A BOSTON 02110 MA USA",
                    "payee": "Auntie Anne's",
                    "memo": "",
                    "transacted_at": 1739275200
                },
                {
                    "id": "TRN-0629ad01-b344-4abd-9b7f-e00e14e1d508",
                    "posted": 1739275200,
                    "amount": "-13.75",
                    "description": "CHIPOTLE 2491 51 BOSTON WHARF RD BOSTON 02110 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1739275200
                },
                {
                    "id": "TRN-030b82f2-ddc2-4bdf-a347-7c4f261006eb",
                    "posted": 1739188800,
                    "amount": "-13.57",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1739188800
                },
                {
                    "id": "TRN-1f976c64-ecee-466f-a049-326beec691c3",
                    "posted": 1739102400,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1739102400
                },
                {
                    "id": "TRN-8afae706-387a-4a63-a4db-b0d7b1898ed2",
                    "posted": 1739016000,
                    "amount": "-9.27",
                    "description": "DUNKIN #330456 Q35 28 WINN ST BURLINGTON 01803 MA USA",
                    "payee": "Dunkin'",
                    "memo": "",
                    "transacted_at": 1739016000
                },
                {
                    "id": "TRN-bfcac96d-de72-4dbb-8174-7944fd9abb63",
                    "posted": 1738929600,
                    "amount": "-13.57",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1738929600
                },
                {
                    "id": "TRN-fa2e403e-d460-4b6d-a726-9077da843185",
                    "posted": 1738843200,
                    "amount": "-8.55",
                    "description": "AUNTIE ANNES MA-110 S STATION 700 ATLANTIC A BOSTON 02110 MA USA",
                    "payee": "Auntie Anne's",
                    "memo": "",
                    "transacted_at": 1738843200
                },
                {
                    "id": "TRN-8a70e0b8-3c30-40fb-997d-ba53d097d338",
                    "posted": 1738843200,
                    "amount": "-2.02",
                    "description": "EVERYDAY 11112001 121 SEAPORT BLVD BOSTON 02210 MA USA",
                    "payee": "Everyday Seaport Boston",
                    "memo": "",
                    "transacted_at": 1738843200
                },
                {
                    "id": "TRN-a4ec2862-bd17-4b26-bf0c-a9dddfed7811",
                    "posted": 1738756800,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1738756800
                },
                {
                    "id": "TRN-4bd35c85-5d6d-4a16-ac00-7b2b04bae885",
                    "posted": 1738756800,
                    "amount": "-6.94",
                    "description": "KFC E685019 30 N BEACON STREET ALLSTON 02134 MA USA",
                    "payee": "KFC",
                    "memo": "",
                    "transacted_at": 1738756800
                },
                {
                    "id": "TRN-69b3757f-343a-45e5-a864-8762e849e98a",
                    "posted": 1738670400,
                    "amount": "-13.57",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1738670400
                },
                {
                    "id": "TRN-a713494d-e45f-4d75-8d38-a52f75cd418f",
                    "posted": 1738670400,
                    "amount": "-36.00",
                    "description": "SOUTH GARAGE 135 SEAPORT BLVD BOSTON 02210 MA USA",
                    "payee": "South Garage Seaport Boston",
                    "memo": "",
                    "transacted_at": 1738670400
                },
                {
                    "id": "TRN-78add116-ae28-4204-9a57-227b03ce0cbc",
                    "posted": 1738584000,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1738584000
                },
                {
                    "id": "TRN-74faddf0-8b97-45d6-927c-ac30b3243b77",
                    "posted": 1738497600,
                    "amount": "-6.96",
                    "description": "SQ *THE COOKIE MONSTAH76 Burlington Mall Road Burlington 01803 MA USA",
                    "payee": "The Cookie Monstah76 Burlington Mall Road Burlington",
                    "memo": "",
                    "transacted_at": 1738497600
                },
                {
                    "id": "TRN-28185942-e22b-4a3c-b003-4ba821544f43",
                    "posted": 1738497600,
                    "amount": "-6.60",
                    "description": "DUNKIN #330456 Q35 28 WINN ST BURLINGTON 01803 MA USA",
                    "payee": "Dunkin'",
                    "memo": "",
                    "transacted_at": 1738497600
                },
                {
                    "id": "TRN-56a54caa-4a24-42a5-886d-34fdaea6e8d9",
                    "posted": 1738411200,
                    "amount": "-15.52",
                    "description": "CHIPOTLE 3333 455 ARSENAL ST WATERTOWN 02472 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1738411200
                },
                {
                    "id": "TRN-f6d9e897-53cc-4112-90f6-e31a06156ae5",
                    "posted": 1738411200,
                    "amount": "-73.73",
                    "description": "VIOC AB1150 118 CAMBRIDGE ST BURLINGTON 01803 MA USA",
                    "payee": "Valvoline",
                    "memo": "",
                    "transacted_at": 1738411200
                },
                {
                    "id": "TRN-30d87818-8d56-4f31-affa-e2649d6096a4",
                    "posted": 1738324800,
                    "amount": "929.11",
                    "description": "ACH Deposit Internet transfer from account ending in 4019",
                    "payee": "Internet Transfer",
                    "memo": "",
                    "transacted_at": 1738324800
                },
                {
                    "id": "TRN-16f6e2b7-ab30-478d-b7e9-0b199c29a0f8",
                    "posted": 1738324800,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1738324800
                },
                {
                    "id": "TRN-a482819a-2f74-42d6-8437-0ab1266d8748",
                    "posted": 1738238400,
                    "amount": "-13.57",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1738238400
                },
                {
                    "id": "TRN-b8759d74-b78d-44ef-9474-0c9e1deef030",
                    "posted": 1738152000,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1738152000
                },
                {
                    "id": "TRN-6f77e767-a5bc-435b-8b56-3853d56b942d",
                    "posted": 1738065600,
                    "amount": "-2.02",
                    "description": "EVERYDAY 11112001 121 SEAPORT BLVD BOSTON 02210 MA USA",
                    "payee": "Everyday Seaport Boston",
                    "memo": "",
                    "transacted_at": 1738065600
                },
                {
                    "id": "TRN-0d7d49e9-0949-43fa-bd8d-b011b4f8a7c2",
                    "posted": 1737979200,
                    "amount": "-8.55",
                    "description": "AUNTIE ANNES MA-110 S STATION 700 ATLANTIC A BOSTON 02110 MA USA",
                    "payee": "Auntie Anne's",
                    "memo": "",
                    "transacted_at": 1737979200
                },
                {
                    "id": "TRN-c76914fc-a79f-4297-98c0-c2f018cb466d",
                    "posted": 1737892800,
                    "amount": "-15.52",
                    "description": "CHIPOTLE 3333 455 ARSENAL ST WATERTOWN 02472 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1737892800
                },
                {
                    "id": "TRN-2080b83a-58f5-42e9-ab77-ecca4c2fdb35",
                    "posted": 1737892800,
                    "amount": "-6.79",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1737892800
                },
                {
                    "id": "TRN-be7e20f7-8203-4b42-9993-bf08470d70ae",
                    "posted": 1737892800,
                    "amount": "-47.39",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1737892800
                },
                {
                    "id": "TRN-ea048959-005a-4abb-b829-3695b1c046dc",
                    "posted": 1737720000,
                    "amount": "-23.36",
                    "description": "LOON MOUNTAIN F&B 2 60 LOON MOUNTAIN RD LINCOLN 03251 NH USA",
                    "payee": "Loon Mountain F&b Lincoln",
                    "memo": "",
                    "transacted_at": 1737720000
                },
                {
                    "id": "TRN-198efe03-facc-40eb-8bac-62413430a836",
                    "posted": 1737720000,
                    "amount": "-3.62",
                    "description": "DUNKIN #330456 Q35 28 WINN ST BURLINGTON 01803 MA USA",
                    "payee": "Dunkin'",
                    "memo": "",
                    "transacted_at": 1737720000
                },
                {
                    "id": "TRN-f3083462-0d36-48de-a522-a9b423da76ac",
                    "posted": 1737633600,
                    "amount": "-13.57",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1737633600
                },
                {
                    "id": "TRN-eff29d29-1d41-4f6f-896e-d6df47771373",
                    "posted": 1737460800,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1737460800
                },
                {
                    "id": "TRN-d5f125fd-9143-42a8-8d44-e3f9c961d73d",
                    "posted": 1737460800,
                    "amount": "-73.19",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1737460800
                },
                {
                    "id": "TRN-703527f9-2505-4964-9f7d-e17c37d112e1",
                    "posted": 1737374400,
                    "amount": "-17.20",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1737374400
                },
                {
                    "id": "TRN-c0c163f1-6762-4804-a66f-bc19bc02cc08",
                    "posted": 1737288000,
                    "amount": "-15.52",
                    "description": "CHIPOTLE 3333 455 ARSENAL ST WATERTOWN 02472 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1737288000
                },
                {
                    "id": "TRN-44f3d9ca-025a-4328-bce2-13badf36073d",
                    "posted": 1737201600,
                    "amount": "-8.01",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1737201600
                },
                {
                    "id": "TRN-2f777e48-5e20-491d-ad45-5976afc544a2",
                    "posted": 1737115200,
                    "amount": "-67.04",
                    "description": "EXXON GIBBS DURHAM 7 DOVER STREET DURHAM 03824 NH USA",
                    "payee": "ExxonMobil",
                    "memo": "",
                    "transacted_at": 1737115200
                },
                {
                    "id": "TRN-a9268309-059d-41fd-b37a-924bba164e84",
                    "posted": 1737115200,
                    "amount": "-33.26",
                    "description": "5GUYS 1666 QSR 56 FORT EDDY RD CONCORD 03301 NH USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1737115200
                },
                {
                    "id": "TRN-dc2bd198-5010-4412-9b75-5b927426f09b",
                    "posted": 1737115200,
                    "amount": "-12.81",
                    "description": "SUGARBUSH THE TUCKER 102 Forest Drive WARREN 05674 VT USA",
                    "payee": "Sugarbush the Tucker Forest Drive Warren",
                    "memo": "",
                    "transacted_at": 1737115200
                },
                {
                    "id": "TRN-f8058f39-222e-4a04-b3e8-9bbb923e30e9",
                    "posted": 1737028800,
                    "amount": "-21.70",
                    "description": "TST*MAD TACO - WAITSFI5101 Main St Waitsfield 05673 VT USA",
                    "payee": "Mad Taco Waitsfi Main",
                    "memo": "",
                    "transacted_at": 1737028800
                },
                {
                    "id": "TRN-f8cb5665-1637-45f7-935d-be32d7fb1a01",
                    "posted": 1736942400,
                    "amount": "-68.84",
                    "description": "SHAWS 0326 27 MAD RIVER ROAD WAITSFIELD 05673 VT USA",
                    "payee": "Shaw's",
                    "memo": "",
                    "transacted_at": 1736942400
                },
                {
                    "id": "TRN-fad4737d-5d8b-4590-960e-550433437b9f",
                    "posted": 1736942400,
                    "amount": "-12.81",
                    "description": "SUGARBUSH THE TUCKER 102 Forest Drive WARREN 05674 VT USA",
                    "payee": "Sugarbush the Tucker Forest Drive Warren",
                    "memo": "",
                    "transacted_at": 1736942400
                },
                {
                    "id": "TRN-91dbbca4-b505-4175-90dd-3fd04b9458db",
                    "posted": 1736942400,
                    "amount": "-4.69",
                    "description": "HOOKSETT IRV COMM MAN 530 WEST RIVER RD HOOKSETT 03106 NH USA",
                    "payee": "Hooksett Irv Comm Man",
                    "memo": "",
                    "transacted_at": 1736942400
                },
                {
                    "id": "TRN-31399d81-4123-4672-849d-50c36f7d70f7",
                    "posted": 1736942400,
                    "amount": "-6.39",
                    "description": "DUNKIN #330456 Q35 28 WINN ST BURLINGTON 01803 MA USA",
                    "payee": "Dunkin'",
                    "memo": "",
                    "transacted_at": 1736942400
                },
                {
                    "id": "TRN-07b5daa7-4741-472c-8972-0dedd070092c",
                    "posted": 1736856000,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1736856000
                },
                {
                    "id": "TRN-e518626d-238f-4283-8278-72ee4081c6d3",
                    "posted": 1736856000,
                    "amount": "-423.99",
                    "description": "AIRBNB * HM58X3KASH 888 BRANNAN ST 4158005959 94103 CA USA",
                    "payee": "Airbnb",
                    "memo": "",
                    "transacted_at": 1736856000
                },
                {
                    "id": "TRN-88094dc1-356a-49ba-be76-0f25169b14aa",
                    "posted": 1736769600,
                    "amount": "-125.32",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1736769600
                },
                {
                    "id": "TRN-4aa18792-932e-4b16-bebe-f68fe34a8f1b",
                    "posted": 1736769600,
                    "amount": "-56.49",
                    "description": "NikePOS_US 20 Eldridge Ave Watertown 02472 MA USA",
                    "payee": "Nike",
                    "memo": "",
                    "transacted_at": 1736769600
                },
                {
                    "id": "TRN-e8a676c8-3741-4770-a7f2-1bc1af10162b",
                    "posted": 1736769600,
                    "amount": "-63.74",
                    "description": "TARGET 00014423550 ARSENAL STREET WATERTOWN 02472 MA USA",
                    "payee": "Target",
                    "memo": "",
                    "transacted_at": 1736769600
                },
                {
                    "id": "TRN-18ee6406-4a4f-42a2-9e48-16edf4e5c3ae",
                    "posted": 1736596800,
                    "amount": "-19.82",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1736596800
                },
                {
                    "id": "TRN-0613b9c5-a348-46da-8701-09fb36634c05",
                    "posted": 1736510400,
                    "amount": "-15.52",
                    "description": "CHIPOTLE 3333 455 ARSENAL ST WATERTOWN 02472 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1736510400
                },
                {
                    "id": "TRN-b672aa32-8a91-480e-8c42-1190e7fcb283",
                    "posted": 1736424000,
                    "amount": "-17.20",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1736424000
                },
                {
                    "id": "TRN-312a48e5-251b-4638-98c4-f5dd01783967",
                    "posted": 1736251200,
                    "amount": "-14.43",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1736251200
                },
                {
                    "id": "TRN-d9bdc283-8cac-4726-bb34-610371286bb8",
                    "posted": 1736251200,
                    "amount": "-6.00",
                    "description": "LOON MOUNTAIN F&B 2 60 LOON MOUNTAIN RD LINCOLN 03251 NH USA",
                    "payee": "Loon Mountain F&b Lincoln",
                    "memo": "",
                    "transacted_at": 1736251200
                },
                {
                    "id": "TRN-0cabbf9f-ffb8-4cec-abaa-48f2817fde64",
                    "posted": 1736251200,
                    "amount": "-5.61",
                    "description": "DUNKIN #301649 Q35 101 LOUDON ROAD CONCORD 03301 NH USA",
                    "payee": "Dunkin'",
                    "memo": "",
                    "transacted_at": 1736251200
                },
                {
                    "id": "TRN-78e9002f-59b9-48db-acd8-65a26415589b",
                    "posted": 1736251200,
                    "amount": "-10.00",
                    "description": "E-ZPASS MA 680 WINTER ST WALTHAM 02451 MA USA",
                    "payee": "E-ZPass",
                    "memo": "",
                    "transacted_at": 1736251200
                },
                {
                    "id": "TRN-5792d621-736f-4e6a-9515-e90df2f39077",
                    "posted": 1736164800,
                    "amount": "-126.96",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1736164800
                },
                {
                    "id": "TRN-6dcc8f40-529b-4106-98a8-8cdab239a85c",
                    "posted": 1736078400,
                    "amount": "-15.52",
                    "description": "CHIPOTLE 3333 455 ARSENAL ST WATERTOWN 02472 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1736078400
                },
                {
                    "id": "TRN-dddff7a4-3078-4b1b-a274-6b9fcfa686e1",
                    "posted": 1736078400,
                    "amount": "-147.62",
                    "description": "THE HOME DEPOT #2602 615 ARSENAL STREET WATERTOWN 024720000 MA USA",
                    "payee": "The Home Depot",
                    "memo": "",
                    "transacted_at": 1736078400
                },
                {
                    "id": "TRN-781adbb1-64de-4810-addf-f1c8eaf56b78",
                    "posted": 1735992000,
                    "amount": "-3.99",
                    "description": "7-ELEVEN 37367 509 CAMBRIDGE STREET ALLSTON 02134 MA USA",
                    "payee": "7-Eleven",
                    "memo": "",
                    "transacted_at": 1735992000
                },
                {
                    "id": "TRN-5cfa3802-10a5-463d-93c3-0323eb467ca5",
                    "posted": 1735992000,
                    "amount": "-39.70",
                    "description": "SHELL OIL 57544918709 140 CAMBRIDGE ST BURLINGTON 01803 MA USA",
                    "payee": "Shell",
                    "memo": "",
                    "transacted_at": 1735992000
                },
                {
                    "id": "TRN-9b9c7af8-eb5e-49a5-a4c2-15ab02674399",
                    "posted": 1735905600,
                    "amount": "-15.52",
                    "description": "CHIPOTLE 3333 455 ARSENAL ST WATERTOWN 02472 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1735905600
                },
                {
                    "id": "TRN-6179fe25-2263-4da5-be9d-6ad21dcd1e86",
                    "posted": 1735905600,
                    "amount": "-19.99",
                    "description": "TARGET 00014423550 ARSENAL STREET WATERTOWN 02472 MA USA",
                    "payee": "Target",
                    "memo": "",
                    "transacted_at": 1735905600
                },
                {
                    "id": "TRN-732293a4-5cb2-416d-b0d8-fa3776ce2b34",
                    "posted": 1735819200,
                    "amount": "-21.92",
                    "description": "TST* SAMMYS PIZZA AND1443 COMMONWEALTH AVE BRIGHTON 02135 MA USA",
                    "payee": "Sammys Pizza and Commonwealth Ave Brighton",
                    "memo": "",
                    "transacted_at": 1735819200
                },
                {
                    "id": "TRN-d0a274cb-fed8-4669-ac0a-eacf8ffe1a25",
                    "posted": 1735732800,
                    "amount": "-17.63",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1735732800
                },
                {
                    "id": "TRN-0a1d43e1-7e1a-46b8-a792-2941b1f894de",
                    "posted": 1735732800,
                    "amount": "-5.94",
                    "description": "CVS/PHARMACY #05382 181 BRIGHTON AVE ALLSTON 02134 MA USA",
                    "payee": "CVS",
                    "memo": "",
                    "transacted_at": 1735732800
                },
                {
                    "id": "TRN-1d5cf282-d594-4077-8ba7-2a5caa356d68",
                    "posted": 1735646400,
                    "amount": "699.83",
                    "description": "ACH Deposit Internet transfer from account ending in 4019",
                    "payee": "Internet Transfer",
                    "memo": "",
                    "transacted_at": 1735646400
                },
                {
                    "id": "TRN-8ff21c95-8b65-48af-8828-8f8e959449da",
                    "posted": 1735646400,
                    "amount": "-14.42",
                    "description": "AMC 0814 BURLINGTON 1020 SOUTH AVENUE BURLINGTON 01803 MA USA",
                    "payee": "AMC Theatres",
                    "memo": "",
                    "transacted_at": 1735646400
                },
                {
                    "id": "TRN-b74face0-a9ac-4c3c-a29b-2ff5fd8fa06b",
                    "posted": 1735560000,
                    "amount": "-15.52",
                    "description": "CHIPOTLE 3333 455 ARSENAL ST WATERTOWN 02472 MA USA",
                    "payee": "Chipotle",
                    "memo": "",
                    "transacted_at": 1735560000
                },
                {
                    "id": "TRN-650a6a78-eb8f-4720-950d-f8ed861772f2",
                    "posted": 1735560000,
                    "amount": "-36.00",
                    "description": "TARGET 00014423550 ARSENAL STREET WATERTOWN 02472 MA USA",
                    "payee": "Target",
                    "memo": "",
                    "transacted_at": 1735560000
                },
                {
                    "id": "TRN-486a68ef-dcd6-4536-afbb-6cedfcd207b8",
                    "posted": 1735473600,
                    "amount": "-15.50",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1735473600
                },
                {
                    "id": "TRN-31691006-e227-4872-82e0-35fb7ff89cc7",
                    "posted": 1735300800,
                    "amount": "100.00",
                    "description": "Apple Cash payment",
                    "payee": "Transfer from Apple Pay",
                    "memo": "",
                    "transacted_at": 1735300800
                },
                {
                    "id": "TRN-ad4db172-c85f-45d2-8ac5-74fbab4b86fc",
                    "posted": 1735214400,
                    "amount": "-16.98",
                    "description": "FIVE GUYS MA 1753 ECOM1223 COMMONWEALTH AVE ALLSTON 02134 MA USA",
                    "payee": "Five Guys",
                    "memo": "",
                    "transacted_at": 1735214400
                },
                {
                    "id": "TRN-7521b8ff-6e89-428d-8d57-3d5f72d90d62",
                    "posted": 1735128000,
                    "amount": "-39.01",
                    "description": "EXXON LAKKIS CORP 343 FRESH POND PKY CAMBRIDGE 02138 MA USA",
                    "payee": "ExxonMobil",
                    "memo": "",
                    "transacted_at": 1735128000
                },
                {
                    "id": "TRN-018e8c07-f639-4756-aaa3-ce5d60f16fb5",
                    "posted": 1735041600,
                    "amount": "-9.92",
                    "description": "McDonalds 4209 1750 SOLDIERS FLD RD BRIGHTON 02135 MA USA",
                    "payee": "McDonald's",
                    "memo": "",
                    "transacted_at": 1735041600
                },
                {
                    "id": "TRN-ae11fbbc-d7fc-4d57-b33c-6953fcea0938",
                    "posted": 1735041600,
                    "amount": "-111.08",
                    "description": "STOP & SHOP 2489 305 Guest Street ALLSTON 02134 MA USA",
                    "payee": "Stop & Shop",
                    "memo": "",
                    "transacted_at": 1735041600
                },
                {
                    "id": "TRN-676178c7-3609-4361-8021-3aaa9c18e96d",
                    "posted": 1734868800,
                    "amount": "-6.98",
                    "description": "7-ELEVEN 37367 509 CAMBRIDGE STREET ALLSTON 02134 MA USA",
                    "payee": "7-Eleven",
                    "memo": "",
                    "transacted_at": 1734868800
                },
                {
                    "id": "TRN-2a35640a-fcb6-4230-889b-81880a30f6a7",
                    "posted": 1734868800,
                    "amount": "-12.00",
                    "description": "SQ *LOVE&FLOUR SEAPORT85 Northern Ave Boston 02210 MA USA",
                    "payee": "Love&flour Seaport85 Northern Ave Boston",
                    "memo": "",
                    "transacted_at": 1734868800
                },
                {
                    "id": "TRN-5debeccd-e424-42c5-ac22-d57dbeb376fa",
                    "posted": 1734868800,
                    "amount": "-12.75",
                    "description": "TST*NEOTB- FOOD TRUCK 100 High Street Suite 12 Boston 02110 MA USA",
                    "payee": "Neotb Food Truck High Street Suite Boston",
                    "memo": "",
                    "transacted_at": 1734868800
                },
                {
                    "id": "TRN-a46965ed-3d8f-45bd-8e02-0e86780eb06a",
                    "posted": 1734782400,
                    "amount": "-10.43",
                    "description": "SQ *THE COOKIE MONSTAH88 Burlington Mall Road Burlington 01803 MA USA",
                    "payee": "The Cookie Monstah88 Burlington Mall Road Burlington",
                    "memo": "",
                    "transacted_at": 1734782400
                },
                {
                    "id": "TRN-a01cc252-bcfe-40f4-a598-1256119036d5",
                    "posted": 1734782400,
                    "amount": "-120.06",
                    "description": "BKST B&N BOSTON U #480660 BEACON ST BOSTON 02215 MA USA",
                    "payee": "B&n Boston U Beacon St",
                    "memo": "",
                    "transacted_at": 1734782400
                },
                {
                    "id": "TRN-12b5241e-5ef0-45f9-a341-7291fead68b4",
                    "posted": 1734696000,
                    "amount": "-10.96",
                    "description": "KFC E685019 30 N BEACON STREET ALLSTON 02134 MA USA",
                    "payee": "KFC",
                    "memo": "",
                    "transacted_at": 1734696000
                },
                {
                    "id": "TRN-8d3e2bbb-509c-43c9-8ef1-f4e7318b26b4",
                    "posted": 1734696000,
                    "amount": "-8.98",
                    "description": "GSU CITY CONVENIENCE 775 COMMONWEALTH AVENUE BOSTON 02215 MA USA",
                    "payee": "Gsu City Convenience Commonwealth Avenue Boston",
                    "memo": "",
                    "transacted_at": 1734696000
                },
                {
                    "id": "TRN-82d87bc0-d62b-4b74-b14a-6f318e729c53",
                    "posted": 1734696000,
                    "amount": "-8.35",
                    "description": "PMUSA 201010 BOSTON 1100 SPRING ST NW ATLANTA 30309 GA USA",
                    "payee": "ParkMobile",
                    "memo": "",
                    "transacted_at": 1734696000
                },
                {
                    "id": "TRN-9ea1395a-9a1b-4042-9a48-4e30485af7f4",
                    "posted": 1734609600,
                    "amount": "-15.50",
                    "description": "PAR*WINGS OVER - SOMER519 SOMERVILLE AVE SOMERVILLE 02143 MA USA",
                    "payee": "Par Wings Over Somer Somerville Ave",
                    "memo": "",
                    "transacted_at": 1734609600
                }
            ],
            "holdings": []
        },
        {
            "org": {
                "domain": "amazon.syf.com",
                "name": "Amazon Store Card",
                "sfin-url": "https://beta-bridge.simplefin.org/simplefin",
                "url": "https://amazon.syf.com/login/",
                "id": "amazon.syf.com"
            },
            "id": "ACT-0f3cc161-aab8-4fe0-8959-8e1c54e925be",
            "name": "Prime Store Card",
            "currency": "USD",
            "balance": "-38.06",
            "available-balance": "0.00",
            "balance-date": 1760055386,
            "transactions": [
                {
                    "id": "TRN-4ef93cd8-e4f2-4351-a4be-92f06860846d",
                    "posted": 1758628800,
                    "amount": "67.96",
                    "description": "AUTOMATIC PAYMENT - THANK YOU",
                    "payee": "Payment",
                    "memo": "AUTOMATIC PAYMENT - THANK YOU",
                    "transacted_at": 1758628800
                },
                {
                    "id": "TRN-3e7107dc-6a6f-443c-ac1f-6e1287577704",
                    "posted": 1757937600,
                    "amount": "-31.70",
                    "description": "AMAZON RETAIL SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Tylenol Extra Strength Pain Re, Vicks SpeedRead Digital Thermo",
                    "transacted_at": 1757937600
                },
                {
                    "id": "TRN-1f30f6b6-4293-4438-9ef8-eed9c9443c26",
                    "posted": 1757937600,
                    "amount": "-6.36",
                    "description": "AMAZON RETAIL SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Tide Stain Remover for Clothes",
                    "transacted_at": 1757937600
                },
                {
                    "id": "TRN-6d2a2135-2f83-4059-8624-ad78a4978624",
                    "posted": 1756036800,
                    "amount": "-30.78",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Highland Glacial Hair Clay Pom, Cremo Sensitive Shave Cream, A",
                    "transacted_at": 1756036800
                },
                {
                    "id": "TRN-470925e8-a824-4b9a-95d7-63417f93248c",
                    "posted": 1755864000,
                    "amount": "197.59",
                    "description": "AUTOMATIC PAYMENT - THANK YOU",
                    "payee": "Payment",
                    "memo": "AUTOMATIC PAYMENT - THANK YOU",
                    "transacted_at": 1755864000
                },
                {
                    "id": "TRN-6d7fc765-091f-4bdb-b11d-43d1e4ed9f15",
                    "posted": 1754395200,
                    "amount": "-37.18",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Travelization Magnetic Poster",
                    "transacted_at": 1754395200
                },
                {
                    "id": "TRN-82eb18a5-f9f4-4f07-a8b3-bfb37b19af42",
                    "posted": 1753790400,
                    "amount": "-32.55",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Boncare 10 Seconds Digital The, Hanes Men's Boxer Soft Breatha, Viking Revolution Sea Salt Spr",
                    "transacted_at": 1753790400
                },
                {
                    "id": "TRN-718563a2-2cb4-4f1b-97e5-a99ecba00ec8",
                    "posted": 1753790400,
                    "amount": "-12.74",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Oralphi Aluminum Toothbrush Tr",
                    "transacted_at": 1753790400
                },
                {
                    "id": "TRN-490807ec-4473-454f-8724-9bac362b48b5",
                    "posted": 1753272000,
                    "amount": "-14.11",
                    "description": "AMAZON RETAIL SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "PURA D'OR Deep Moisturizing Bi",
                    "transacted_at": 1753272000
                },
                {
                    "id": "TRN-a2dc77f6-4f12-468c-be87-c360eca6f59d",
                    "posted": 1753272000,
                    "amount": "188.27",
                    "description": "AUTOMATIC PAYMENT - THANK YOU",
                    "payee": "Payment",
                    "memo": "AUTOMATIC PAYMENT - THANK YOU",
                    "transacted_at": 1753272000
                },
                {
                    "id": "TRN-a900bb58-26f0-463e-bc66-c01778054a31",
                    "posted": 1751976000,
                    "amount": "-71.36",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "JMIERR Mens 5 inch Shorts - Ca, Nesugar G3 Steamer for Clothes, Morfone Travel Bottles Set for",
                    "transacted_at": 1751976000
                },
                {
                    "id": "TRN-318ac635-11b6-4429-bdc2-1c046b1b5804",
                    "posted": 1751976000,
                    "amount": "-45.14",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Wrangler Authentics Men's Twil, JMIERR Mens 5 inch Shorts - Ca",
                    "transacted_at": 1751976000
                },
                {
                    "id": "TRN-f7ee622e-e07f-4da0-b687-68e4103bf678",
                    "posted": 1751889600,
                    "amount": "-21.69",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Mini First Aid Kit - 120 Piece, Hanz de Fuko Claymation - Prem",
                    "transacted_at": 1751889600
                },
                {
                    "id": "TRN-b92c0cea-b0da-4551-89cb-f0e2d4e46211",
                    "posted": 1750680000,
                    "amount": "201.22",
                    "description": "AUTOMATIC PAYMENT - THANK YOU",
                    "payee": "Payment",
                    "memo": "AUTOMATIC PAYMENT - THANK YOU",
                    "transacted_at": 1750680000
                },
                {
                    "id": "TRN-764a51ee-33b7-45ea-8ea1-fe27d2b0060f",
                    "posted": 1750161600,
                    "amount": "-24.90",
                    "description": "AMAZON RETAIL SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Amazon Essentials Men's Slim-F",
                    "transacted_at": 1750161600
                },
                {
                    "id": "TRN-47379055-60fe-4fef-877e-3d549dcefb8d",
                    "posted": 1750161600,
                    "amount": "-86.94",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Alimens & Gentle Mens Linen Sh, Wrangler Authentics Men's Rela, Hanes Mens Double Tough Socks , maamgic Mens 5\" Gym Running Sh",
                    "transacted_at": 1750161600
                },
                {
                    "id": "TRN-b53fd62a-14d8-4d4e-9c34-8ab086c81c9b",
                    "posted": 1749470400,
                    "amount": "-21.19",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Native Body Wash Contains Natu",
                    "transacted_at": 1749470400
                },
                {
                    "id": "TRN-44650b0b-19a7-4c65-b548-6ff66d716197",
                    "posted": 1748779200,
                    "amount": "-55.24",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Tea Tree Hair and Body Moistur, Sud Scrub? Antimicrobial Silic",
                    "transacted_at": 1748779200
                },
                {
                    "id": "TRN-81a10dfe-da27-4187-ae12-5f1f397ec0d2",
                    "posted": 1748001600,
                    "amount": "174.86",
                    "description": "AUTOMATIC PAYMENT - THANK YOU",
                    "payee": "Payment",
                    "memo": "AUTOMATIC PAYMENT - THANK YOU",
                    "transacted_at": 1748001600
                },
                {
                    "id": "TRN-be744c30-f90f-4384-a0e3-4d7be706180d",
                    "posted": 1748001600,
                    "amount": "-54.60",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Molly's Suds Dishwasher Pods |, Amazon Basics Stainless Steel",
                    "transacted_at": 1748001600
                },
                {
                    "id": "TRN-3e3018b3-4583-477f-9b90-f247623baef3",
                    "posted": 1747569600,
                    "amount": "-22.30",
                    "description": "AMAZON RETAIL SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "PURA D'OR 16 Oz Original Gold",
                    "transacted_at": 1747569600
                },
                {
                    "id": "TRN-52b6b483-c1eb-41fe-ac68-841a6d3e26ca",
                    "posted": 1746964800,
                    "amount": "-4.87",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Nalgene Monochrome BPA-Free Re",
                    "transacted_at": 1746964800
                },
                {
                    "id": "TRN-8bc3d5dd-73d8-4bc0-9d54-156a753ec57d",
                    "posted": 1746792000,
                    "amount": "-38.44",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "The Ordinary Caffeine Solution, BulkSupplements.com Soy Protei",
                    "transacted_at": 1746792000
                },
                {
                    "id": "TRN-e8fc8ebd-ea06-4d2a-baad-f43fdc8d609b",
                    "posted": 1746273600,
                    "amount": "-81.01",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "The Ordinary Multi-Peptide Ser, Waterproof Mattress Protector , Queen Size 4 Piece Sheet Set -, Degree Men Original Deodorant",
                    "transacted_at": 1746273600
                },
                {
                    "id": "TRN-136d4ee0-385f-4a43-acc9-0a46be00332c",
                    "posted": 1745409600,
                    "amount": "73.55",
                    "description": "AUTOMATIC PAYMENT - THANK YOU",
                    "payee": "Payment",
                    "memo": "AUTOMATIC PAYMENT - THANK YOU",
                    "transacted_at": 1745409600
                },
                {
                    "id": "TRN-9bae3cfa-afff-4ae1-9b14-07b4e47b3f5c",
                    "posted": 1745409600,
                    "amount": "-27.42",
                    "description": "AMAZON RETAIL SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Hanes mens Hanes Men's Socks , Yankee Candle MidSummer's Nigh",
                    "transacted_at": 1745409600
                },
                {
                    "id": "TRN-c4511b14-76b6-4f87-87fd-f67cfbab445f",
                    "posted": 1745409600,
                    "amount": "-65.26",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "GRAMVAL Running Shorts 6\" Quic, American Soft Linen Luxury Was, FitBeast Grip Strengthener For, Hornet Watersports Dragon Boat",
                    "transacted_at": 1745409600
                },
                {
                    "id": "TRN-0d119142-cc42-4e4e-81a0-70856e2edde8",
                    "posted": 1744977600,
                    "amount": "-21.53",
                    "description": "AMAZON MARKETPLACE SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "Lamicall Adjustable Cell Phone, Albanese World's Best 12 Flavo",
                    "transacted_at": 1744977600
                },
                {
                    "id": "TRN-d0153a13-0ae2-4638-be26-f7381fdf25e4",
                    "posted": 1744718400,
                    "amount": "-21.24",
                    "description": "AMAZON RETAIL SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "REVLON Turbo Hair Dryer with A",
                    "transacted_at": 1744718400
                },
                {
                    "id": "TRN-9fb1a6b3-1937-439d-8dd0-fc45e1557549",
                    "posted": 1744632000,
                    "amount": "-0.39",
                    "description": "AMAZON RETAIL SEATTLE WA",
                    "payee": "Amazon",
                    "memo": "BLACK+DECKER Plier Set, 4-Piec",
                    "transacted_at": 1744632000
                }
            ],
            "holdings": []
        },
        {
            "org": {
                "domain": "investor.vanguard.com",
                "name": "Vanguard",
                "sfin-url": "https://beta-bridge.simplefin.org/simplefin",
                "url": "https://investor.vanguard.com/home",
                "id": "investor.vanguard.com"
            },
            "id": "ACT-34e6a7ed-1744-4067-9d08-240a9683bca1",
            "name": "Ethan Joseph Rousseau - Brokerage Account",
            "currency": "",
            "balance": "36966.22",
            "available-balance": "0.00",
            "balance-date": 1761440854,
            "transactions": [
                {
                    "id": "TRN-f815a822-4de4-4340-8e31-51455e704a64",
                    "posted": 1759924800,
                    "amount": "-1.15",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1759924800
                },
                {
                    "id": "TRN-a1fd739b-d3da-45dc-b3e9-4d65e501bf2f",
                    "posted": 1759838400,
                    "amount": "1.15",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1759838400
                },
                {
                    "id": "TRN-53f8eedb-80e7-4c1f-88cc-53148e9c8641",
                    "posted": 1759838400,
                    "amount": "1.15",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1759838400
                },
                {
                    "id": "TRN-6da6330d-2f9b-4d67-a068-d6b042eeee60",
                    "posted": 1759752000,
                    "amount": "3342.63",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1759752000
                },
                {
                    "id": "TRN-da3b019c-71e3-4e72-8a73-e74c063d0d44",
                    "posted": 1759752000,
                    "amount": "-3343.78",
                    "description": "CASH",
                    "payee": "Cash",
                    "memo": "",
                    "transacted_at": 1759752000
                },
                {
                    "id": "TRN-02ef7d68-ec00-44f0-b5f0-c87543e33cc6",
                    "posted": 1759492800,
                    "amount": "-3173.92",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1759492800
                },
                {
                    "id": "TRN-25465d98-bd7a-4dc2-8dab-722015f1449f",
                    "posted": 1759406400,
                    "amount": "3173.89",
                    "description": "APPLE INC",
                    "payee": "Apple",
                    "memo": "",
                    "transacted_at": 1759406400
                },
                {
                    "id": "TRN-17bebad1-0115-49f7-8050-97c2eb674cf4",
                    "posted": 1759406400,
                    "amount": "0.03",
                    "description": "NVIDIA CORP",
                    "payee": "Nvidia",
                    "memo": "",
                    "transacted_at": 1759406400
                },
                {
                    "id": "TRN-de207360-3acd-451b-9654-e93cedcad2e0",
                    "posted": 1759320000,
                    "amount": "45.86",
                    "description": "VANGUARD S&P 500 INDEX ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1759320000
                },
                {
                    "id": "TRN-6ade71f7-12af-4001-82e1-c81bf5d96d3b",
                    "posted": 1759320000,
                    "amount": "-45.86",
                    "description": "VANGUARD S&P 500 INDEX ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1759320000
                },
                {
                    "id": "TRN-a2e8bb10-1c21-4782-8ece-c51024dd7610",
                    "posted": 1759233600,
                    "amount": "3.97",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1759233600
                },
                {
                    "id": "TRN-200a3b44-4da7-46cd-9796-9c333a84eaa0",
                    "posted": 1759233600,
                    "amount": "841.32",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1759233600
                },
                {
                    "id": "TRN-0557bceb-7214-4a92-a505-cc44eb2be9ed",
                    "posted": 1759233600,
                    "amount": "-3.97",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1759233600
                },
                {
                    "id": "TRN-b31d5901-9b27-4a8f-bfbf-cd55ef5dc50b",
                    "posted": 1759147200,
                    "amount": "-841.32",
                    "description": "TECHNOLOGY SELECT SECTOR SPDR ETF",
                    "payee": "Technology Select Sector Etf",
                    "memo": "",
                    "transacted_at": 1759147200
                },
                {
                    "id": "TRN-0f114e45-f115-4ba6-b41d-119f0de077d4",
                    "posted": 1758888000,
                    "amount": "30.44",
                    "description": "VANGUARD EXTENDED MARKET ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1758888000
                },
                {
                    "id": "TRN-1fab4409-9f96-4aa9-8691-37c4655af394",
                    "posted": 1758888000,
                    "amount": "-30.44",
                    "description": "VANGUARD EXTENDED MARKET ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1758888000
                },
                {
                    "id": "TRN-4f787c41-d45c-4e92-a4ee-8b249044b002",
                    "posted": 1758715200,
                    "amount": "-6.29",
                    "description": "TECHNOLOGY SELECT SECTOR SPDR ETF",
                    "payee": "Technology Select Sector Etf",
                    "memo": "",
                    "transacted_at": 1758715200
                },
                {
                    "id": "TRN-c35022d6-d799-48e1-8f51-4d2d73ddc1ee",
                    "posted": 1758715200,
                    "amount": "6.29",
                    "description": "TECHNOLOGY SELECT SECTOR SPDR ETF",
                    "payee": "Technology Select Sector Etf",
                    "memo": "",
                    "transacted_at": 1758715200
                },
                {
                    "id": "TRN-3c452558-5b98-454e-8262-af0d603297d5",
                    "posted": 1757332800,
                    "amount": "999.91",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1757332800
                },
                {
                    "id": "TRN-16d71508-341a-492a-83db-6430d432a31f",
                    "posted": 1757073600,
                    "amount": "-399.98",
                    "description": "VANGUARD EXTENDED MARKET ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1757073600
                },
                {
                    "id": "TRN-89a837d3-3c1e-420b-8cec-a8a38448dad7",
                    "posted": 1757073600,
                    "amount": "-599.93",
                    "description": "VANGUARD S&P 500 INDEX ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1757073600
                },
                {
                    "id": "TRN-a71fce69-6a01-48db-ac4e-9b5c9759afa7",
                    "posted": 1756814400,
                    "amount": "-1500.00",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1756814400
                },
                {
                    "id": "TRN-7285d458-4234-4d37-aac7-86b6b4d0cfed",
                    "posted": 1756814400,
                    "amount": "1500.00",
                    "description": "CASH",
                    "payee": "Cash",
                    "memo": "",
                    "transacted_at": 1756814400
                },
                {
                    "id": "TRN-ae4e9d5d-7767-486d-9ebd-77e7a47de2db",
                    "posted": 1756468800,
                    "amount": "-3.39",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1756468800
                },
                {
                    "id": "TRN-5c0e38f1-4a21-4d88-a17e-3fadf232ae41",
                    "posted": 1756468800,
                    "amount": "3.39",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1756468800
                },
                {
                    "id": "TRN-6af96140-4e59-4dfc-a6a1-d5a078c08bae",
                    "posted": 1755172800,
                    "amount": "-3.21",
                    "description": "APPLE INC",
                    "payee": "Apple",
                    "memo": "",
                    "transacted_at": 1755172800
                },
                {
                    "id": "TRN-4cbf48a7-f114-4154-960b-08098e0931e3",
                    "posted": 1755172800,
                    "amount": "3.21",
                    "description": "APPLE INC",
                    "payee": "Apple",
                    "memo": "",
                    "transacted_at": 1755172800
                },
                {
                    "id": "TRN-2c84f2c0-27c8-4e9f-bddf-05f249430c7f",
                    "posted": 1755000000,
                    "amount": "1021.29",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1755000000
                },
                {
                    "id": "TRN-69230d95-4b3e-4fba-b9d5-2232d76b6484",
                    "posted": 1754913600,
                    "amount": "-475.20",
                    "description": "RIVIAN AUTOMOTIVE INC CL A",
                    "payee": "Rivian Automotive Inc",
                    "memo": "",
                    "transacted_at": 1754913600
                },
                {
                    "id": "TRN-a8b29ef1-9914-4ac8-98a2-04854c7a688f",
                    "posted": 1754913600,
                    "amount": "-546.09",
                    "description": "NVIDIA CORP",
                    "payee": "Nvidia",
                    "memo": "",
                    "transacted_at": 1754913600
                },
                {
                    "id": "TRN-546959a4-9066-41a9-b5a8-bd514f434663",
                    "posted": 1754654400,
                    "amount": "999.95",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1754654400
                },
                {
                    "id": "TRN-42ec3ccf-d1f7-4d50-891f-c21e47f81072",
                    "posted": 1754568000,
                    "amount": "-399.98",
                    "description": "VANGUARD EXTENDED MARKET ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1754568000
                },
                {
                    "id": "TRN-3ca6d711-f17c-4e2d-9d26-cf547d55cb54",
                    "posted": 1754568000,
                    "amount": "-599.97",
                    "description": "VANGUARD S&P 500 INDEX ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1754568000
                },
                {
                    "id": "TRN-0c6a5351-ab73-438f-b106-9abf9df7af58",
                    "posted": 1754308800,
                    "amount": "-1500.00",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1754308800
                },
                {
                    "id": "TRN-da87f71a-d7a5-45e6-8a83-8e1863427f8b",
                    "posted": 1754308800,
                    "amount": "1500.00",
                    "description": "CASH",
                    "payee": "Cash",
                    "memo": "",
                    "transacted_at": 1754308800
                },
                {
                    "id": "TRN-80b614d2-39e2-4cca-8461-5de100f247a8",
                    "posted": 1753963200,
                    "amount": "4.30",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1753963200
                },
                {
                    "id": "TRN-18b47a9b-91b2-4f90-8abd-8996a44f7b50",
                    "posted": 1753963200,
                    "amount": "-4.30",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1753963200
                },
                {
                    "id": "TRN-1ab97b4a-7496-4a3d-a759-29b02110fd46",
                    "posted": 1751976000,
                    "amount": "999.89",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1751976000
                },
                {
                    "id": "TRN-731fbef4-1a16-4f80-8447-2cb51979972d",
                    "posted": 1751889600,
                    "amount": "-399.97",
                    "description": "VANGUARD EXTENDED MARKET ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1751889600
                },
                {
                    "id": "TRN-ea556951-246d-4180-8c51-32040babe9e2",
                    "posted": 1751889600,
                    "amount": "-599.92",
                    "description": "VANGUARD S&P 500 INDEX ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1751889600
                },
                {
                    "id": "TRN-c068a4fa-07fd-4b4b-a4f2-3db39444f91e",
                    "posted": 1751457600,
                    "amount": "-1500.00",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1751457600
                },
                {
                    "id": "TRN-9c437dc3-24eb-4496-9d53-7ff8f454579c",
                    "posted": 1751457600,
                    "amount": "1500.00",
                    "description": "CASH",
                    "payee": "Cash",
                    "memo": "",
                    "transacted_at": 1751457600
                },
                {
                    "id": "TRN-fb121dd7-ea0e-4b4d-b5b3-f4657bade58e",
                    "posted": 1751457600,
                    "amount": "-40.49",
                    "description": "VANGUARD S&P 500 INDEX ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1751457600
                },
                {
                    "id": "TRN-9a58de44-2fb4-4cfd-9794-b5a561392ac6",
                    "posted": 1751457600,
                    "amount": "40.49",
                    "description": "VANGUARD S&P 500 INDEX ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1751457600
                },
                {
                    "id": "TRN-dca085f0-3206-416f-9706-d765db2b7a21",
                    "posted": 1751284800,
                    "amount": "-2.54",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1751284800
                },
                {
                    "id": "TRN-a4eed3fd-3300-4b69-b1b6-51bc3d9adc5c",
                    "posted": 1751284800,
                    "amount": "2.54",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1751284800
                },
                {
                    "id": "TRN-32c9970b-351c-4ff4-b986-2c9c99c1af4c",
                    "posted": 1751284800,
                    "amount": "24.95",
                    "description": "VANGUARD EXTENDED MARKET ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1751284800
                },
                {
                    "id": "TRN-837582ab-552f-4378-ab89-33a8cea39585",
                    "posted": 1751284800,
                    "amount": "-24.95",
                    "description": "VANGUARD EXTENDED MARKET ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1751284800
                },
                {
                    "id": "TRN-b7c66666-f4b5-4641-a2c9-54254271332f",
                    "posted": 1750852800,
                    "amount": "6.97",
                    "description": "TECHNOLOGY SELECT SECTOR SPDR ETF",
                    "payee": "Technology Select Sector Etf",
                    "memo": "",
                    "transacted_at": 1750852800
                },
                {
                    "id": "TRN-6a03089d-ad37-414d-961c-878ec7822091",
                    "posted": 1750852800,
                    "amount": "-6.97",
                    "description": "TECHNOLOGY SELECT SECTOR SPDR ETF",
                    "payee": "Technology Select Sector Etf",
                    "memo": "",
                    "transacted_at": 1750852800
                },
                {
                    "id": "TRN-7664cc8d-950a-4ad9-885a-7296007eb8ec",
                    "posted": 1749470400,
                    "amount": "999.93",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1749470400
                },
                {
                    "id": "TRN-6debbda6-81f3-4662-abf4-8b3ddf909c0e",
                    "posted": 1749211200,
                    "amount": "-399.97",
                    "description": "VANGUARD EXTENDED MARKET ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1749211200
                },
                {
                    "id": "TRN-55d3a480-e27c-434b-b547-74b0cd20cb79",
                    "posted": 1749211200,
                    "amount": "-599.96",
                    "description": "VANGUARD S&P 500 INDEX ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1749211200
                },
                {
                    "id": "TRN-dc2ef86a-6d37-4539-8fe8-37748cbac868",
                    "posted": 1748865600,
                    "amount": "-1500.00",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1748865600
                },
                {
                    "id": "TRN-67a9d957-7c16-4e01-aedc-c852d1e3b0a2",
                    "posted": 1748865600,
                    "amount": "1500.00",
                    "description": "CASH",
                    "payee": "Cash",
                    "memo": "",
                    "transacted_at": 1748865600
                },
                {
                    "id": "TRN-089a5226-e445-42b9-b7fe-064a544a43f9",
                    "posted": 1748606400,
                    "amount": "-1.32",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1748606400
                },
                {
                    "id": "TRN-35c12e61-f24a-4187-9e31-cf2220fc5bbc",
                    "posted": 1748606400,
                    "amount": "1.32",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1748606400
                },
                {
                    "id": "TRN-357de408-9536-45f4-b1e8-1fa3317b8e96",
                    "posted": 1747310400,
                    "amount": "3.21",
                    "description": "APPLE INC",
                    "payee": "Apple",
                    "memo": "",
                    "transacted_at": 1747310400
                },
                {
                    "id": "TRN-7774fe0c-fc87-455b-90b8-fe9e2c6fbf59",
                    "posted": 1747310400,
                    "amount": "-3.21",
                    "description": "APPLE INC",
                    "payee": "Apple",
                    "memo": "",
                    "transacted_at": 1747310400
                },
                {
                    "id": "TRN-e59eead1-127e-4503-8e1d-c1557301aab1",
                    "posted": 1747051200,
                    "amount": "491.58",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1747051200
                },
                {
                    "id": "TRN-dcaec594-1ae9-4092-a096-5856d81779c8",
                    "posted": 1746792000,
                    "amount": "-491.58",
                    "description": "RIVIAN AUTOMOTIVE INC CL A",
                    "payee": "Rivian Automotive Inc",
                    "memo": "",
                    "transacted_at": 1746792000
                },
                {
                    "id": "TRN-f4beeb9c-03a8-4bbd-93f3-0d4ba12a4adc",
                    "posted": 1746705600,
                    "amount": "999.92",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1746705600
                },
                {
                    "id": "TRN-7557be08-6c8a-459b-8e67-7d21665eebfe",
                    "posted": 1746619200,
                    "amount": "-399.98",
                    "description": "VANGUARD EXTENDED MARKET ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1746619200
                },
                {
                    "id": "TRN-a1b10305-9c4c-4978-8462-fc2ab310cdb2",
                    "posted": 1746619200,
                    "amount": "-599.94",
                    "description": "VANGUARD S&P 500 INDEX ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1746619200
                },
                {
                    "id": "TRN-e6f7c3d7-82a6-4d4d-9e24-f81be3b291e0",
                    "posted": 1746187200,
                    "amount": "-1500.00",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1746187200
                },
                {
                    "id": "TRN-a7a939f4-55cc-436c-8c7c-09c2bc515e4b",
                    "posted": 1746187200,
                    "amount": "1500.00",
                    "description": "CASH",
                    "payee": "Cash",
                    "memo": "",
                    "transacted_at": 1746187200
                },
                {
                    "id": "TRN-b2f5f958-dc5c-4d4b-ac99-371e275f316d",
                    "posted": 1746014400,
                    "amount": "0.02",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1746014400
                },
                {
                    "id": "TRN-2c118872-6032-472a-b8fd-25d33e738936",
                    "posted": 1746014400,
                    "amount": "-0.02",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1746014400
                },
                {
                    "id": "TRN-1f13a516-d9f7-476c-b153-0f6f4bf5be95",
                    "posted": 1744200000,
                    "amount": "-8.11",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1744200000
                },
                {
                    "id": "TRN-69136dd9-2710-4d7d-93cc-8c682b3681e0",
                    "posted": 1744200000,
                    "amount": "300.00",
                    "description": "CASH",
                    "payee": "Cash",
                    "memo": "",
                    "transacted_at": 1744200000
                },
                {
                    "id": "TRN-8567a1e6-fc80-4cb9-83cc-5a416c7d40dd",
                    "posted": 1744113600,
                    "amount": "707.45",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1744113600
                },
                {
                    "id": "TRN-12b8a3b5-6b23-4863-9eab-70229bbdcc24",
                    "posted": 1744113600,
                    "amount": "0.57",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1744113600
                },
                {
                    "id": "TRN-7f78de67-8829-4090-847e-b7335610514c",
                    "posted": 1744027200,
                    "amount": "-399.98",
                    "description": "VANGUARD EXTENDED MARKET ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1744027200
                },
                {
                    "id": "TRN-ffa16006-222e-4c69-bcf4-cc1461d2e1a5",
                    "posted": 1744027200,
                    "amount": "-599.93",
                    "description": "VANGUARD S&P 500 INDEX ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1744027200
                },
                {
                    "id": "TRN-109bbb48-ba1d-4caf-b565-3170165c6a43",
                    "posted": 1743422400,
                    "amount": "-3.23",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1743422400
                },
                {
                    "id": "TRN-17a6128a-4727-4ddc-b583-13a7cd4b01d1",
                    "posted": 1743422400,
                    "amount": "3.23",
                    "description": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "payee": "VANGUARD FEDERAL MONEY MARKET INVESTOR CL",
                    "memo": "",
                    "transacted_at": 1743422400
                },
                {
                    "id": "TRN-380ddc2c-9f44-4a4c-a91b-00cf88ff5d4c",
                    "posted": 1743422400,
                    "amount": "35.46",
                    "description": "VANGUARD S&P 500 INDEX ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1743422400
                },
                {
                    "id": "TRN-7d00d2f6-171d-4493-90e4-6932fc9c28ed",
                    "posted": 1743422400,
                    "amount": "-35.46",
                    "description": "VANGUARD S&P 500 INDEX ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1743422400
                },
                {
                    "id": "TRN-f36bd5ee-78a4-41b2-8e93-342549d2604f",
                    "posted": 1743076800,
                    "amount": "-24.21",
                    "description": "VANGUARD EXTENDED MARKET ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1743076800
                },
                {
                    "id": "TRN-27afbd58-aed2-4eee-af09-51e9b0460dfb",
                    "posted": 1743076800,
                    "amount": "24.21",
                    "description": "VANGUARD EXTENDED MARKET ETF",
                    "payee": "Vanguard",
                    "memo": "",
                    "transacted_at": 1743076800
                },
                {
                    "id": "TRN-caf70ecd-0cc9-46c6-8629-32634f91cdca",
                    "posted": 1742990400,
                    "amount": "6.57",
                    "description": "TECHNOLOGY SELECT SECTOR SPDR ETF",
                    "payee": "Technology Select Sector Etf",
                    "memo": "",
                    "transacted_at": 1742990400
                },
                {
                    "id": "TRN-fbda2fee-07df-426a-a860-9b67e16e5e2f",
                    "posted": 1742990400,
                    "amount": "-6.57",
                    "description": "TECHNOLOGY SELECT SECTOR SPDR ETF",
                    "payee": "Technology Select Sector Etf",
                    "memo": "",
                    "transacted_at": 1742990400
                }
            ],
            "holdings": [
                {
                    "id": "HOL-3c63b407-dacc-4ae3-9f2d-212403271590",
                    "created": 1750118919,
                    "currency": "USD",
                    "cost_basis": "966.78",
                    "description": "Rivian Automotive Inc",
                    "market_value": "973.50",
                    "purchase_price": "0.00",
                    "shares": "75.00",
                    "symbol": "RIVN"
                },
                {
                    "id": "HOL-29aacb30-fd68-4ab8-831e-c9e5ff8229ac",
                    "created": 1750118919,
                    "currency": "USD",
                    "cost_basis": "369.04",
                    "description": "Advanced Micro Devices Inc",
                    "market_value": "1011.68",
                    "purchase_price": "0.00",
                    "shares": "4.00",
                    "symbol": "AMD"
                },
                {
                    "id": "HOL-e6bb39d5-56a4-457d-aa08-3bb9474336c8",
                    "created": 1750118919,
                    "currency": "USD",
                    "cost_basis": "9732.19",
                    "description": "Vanguard 500 Index Fund",
                    "market_value": "16453.62",
                    "purchase_price": "0.00",
                    "shares": "26.43",
                    "symbol": "VOO"
                },
                {
                    "id": "HOL-1e39c533-8ed6-4fd6-95af-bc56fae548f0",
                    "created": 1750118919,
                    "currency": "USD",
                    "cost_basis": "7589.46",
                    "description": "Vanguard Extended Market Index Fund",
                    "market_value": "11307.07",
                    "purchase_price": "0.00",
                    "shares": "52.95",
                    "symbol": "VXF"
                },
                {
                    "id": "HOL-1b03ef7e-179a-4f2c-a16b-5ba21b61cbf8",
                    "created": 1750118919,
                    "currency": "USD",
                    "cost_basis": "436.35",
                    "description": "PTC Inc",
                    "market_value": "614.43",
                    "purchase_price": "0.00",
                    "shares": "3.00",
                    "symbol": "PTC"
                },
                {
                    "id": "HOL-ee3e87b1-1cee-4dda-8f01-8131003a430b",
                    "created": 1750118919,
                    "currency": "USD",
                    "cost_basis": "0.00",
                    "description": "Vanguard Federal Money Market Fund",
                    "market_value": "1.15",
                    "purchase_price": "0.00",
                    "shares": "1.15",
                    "symbol": "VMFXX"
                },
                {
                    "id": "HOL-0cf3acc3-a7ae-4d96-acdb-845bd42f010b",
                    "created": 1750118919,
                    "currency": "USD",
                    "cost_basis": "3479.95",
                    "description": "Technology Select Sector SPDR® Fund",
                    "market_value": "6045.99",
                    "purchase_price": "0.00",
                    "shares": "20.59",
                    "symbol": "XLK"
                },
                {
                    "id": "HOL-87b88a02-bad6-4f95-9d1c-260edf1c0b97",
                    "created": 1754973257,
                    "currency": "USD",
                    "cost_basis": "546.09",
                    "description": "NVIDIA Corp",
                    "market_value": "558.78",
                    "purchase_price": "0.00",
                    "shares": "3.00",
                    "symbol": "NVDA"
                }
            ]
        },
        {
            "org": {
                "domain": "investor.vanguard.com",
                "name": "Vanguard",
                "sfin-url": "https://beta-bridge.simplefin.org/simplefin",
                "url": "https://investor.vanguard.com/home",
                "id": "investor.vanguard.com"
            },
            "id": "ACT-eb1cbac6-21ca-4234-808e-345dda78b89b",
            "name": "Ethan Joseph Rousseau, John R Rousseau Cust - UTMA Brokerage Account",
            "currency": "",
            "balance": "0.00",
            "available-balance": "0.00",
            "balance-date": 1761440854,
            "transactions": [],
            "holdings": [
                {
                    "id": "HOL-c0c7e89b-4695-437d-8f72-c2ea85e9aeb6",
                    "created": 1750118919,
                    "currency": "USD",
                    "cost_basis": "0.00",
                    "description": "Vanguard Federal Money Market Fund",
                    "market_value": "0.00",
                    "purchase_price": "0.00",
                    "shares": "0.00",
                    "symbol": "VMFXX"
                }
            ]
        },
        {
            "org": {
                "domain": "www.troweprice.com",
                "name": "T. Rowe Price",
                "sfin-url": "https://beta-bridge.simplefin.org/simplefin",
                "url": "https://www.troweprice.com",
                "id": "www.troweprice.com"
            },
            "id": "ACT-c4d90b1d-73a0-4713-839d-be728b0b53b8",
            "name": "PTC 401(K) SAVINGS PLAN",
            "currency": "",
            "balance": "7521.08",
            "available-balance": "0.00",
            "balance-date": 1761365669,
            "transactions": [
                {
                    "id": "TRN-f7343321-611a-40cf-8804-f255eb51b987",
                    "posted": 1761307200,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1761307200
                },
                {
                    "id": "TRN-5d48a3cd-8ade-4caa-babb-d45ac7601edb",
                    "posted": 1761307200,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1761307200
                },
                {
                    "id": "TRN-24373fdb-d444-41d2-94a2-a47ba76513bb",
                    "posted": 1760097600,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1760097600
                },
                {
                    "id": "TRN-62676961-3b99-495d-b6b8-a228d412cbe3",
                    "posted": 1760097600,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1760097600
                },
                {
                    "id": "TRN-f20e027e-5baf-463e-abad-8218a180d722",
                    "posted": 1759492800,
                    "amount": "6.82",
                    "description": "EARNINGS - DIVIDENDS",
                    "payee": "Dividend",
                    "memo": "",
                    "transacted_at": 1759492800
                },
                {
                    "id": "TRN-e57ff55a-cc62-433a-9d29-a70b55ce551f",
                    "posted": 1759492800,
                    "amount": "13.64",
                    "description": "EARNINGS - DIVIDENDS",
                    "payee": "Dividend",
                    "memo": "",
                    "transacted_at": 1759492800
                },
                {
                    "id": "TRN-b22b4838-cb09-4215-9440-b295e40b1e41",
                    "posted": 1759233600,
                    "amount": "0.01",
                    "description": "Exchange",
                    "payee": "Exchange",
                    "memo": "",
                    "transacted_at": 1759233600
                },
                {
                    "id": "TRN-fce978b3-f95c-4567-ad65-b893903d8a2d",
                    "posted": 1759233600,
                    "amount": "0.02",
                    "description": "Exchange",
                    "payee": "Exchange",
                    "memo": "",
                    "transacted_at": 1759233600
                },
                {
                    "id": "TRN-9463b573-218b-4a9e-822c-5d48ca8d4cc8",
                    "posted": 1759233600,
                    "amount": "-0.06",
                    "description": "FEES",
                    "payee": "Fees",
                    "memo": "",
                    "transacted_at": 1759233600
                },
                {
                    "id": "TRN-2c276235-ad2d-4038-b9bc-376cb8d879e3",
                    "posted": 1759233600,
                    "amount": "-0.12",
                    "description": "FEES",
                    "payee": "Fees",
                    "memo": "",
                    "transacted_at": 1759233600
                },
                {
                    "id": "TRN-5d97c8d9-28b3-4cf9-8b3c-b50e9a3c708a",
                    "posted": 1759233600,
                    "amount": "0.17",
                    "description": "Exchange",
                    "payee": "Exchange",
                    "memo": "",
                    "transacted_at": 1759233600
                },
                {
                    "id": "TRN-8bf65cab-1ec2-420d-8405-4b34203f1a48",
                    "posted": 1759233600,
                    "amount": "0.33",
                    "description": "Exchange",
                    "payee": "Exchange",
                    "memo": "",
                    "transacted_at": 1759233600
                },
                {
                    "id": "TRN-e934791b-b6bf-44fb-9cc7-bbfd480b1bcb",
                    "posted": 1759233600,
                    "amount": "-1.67",
                    "description": "FEES",
                    "payee": "Fees",
                    "memo": "",
                    "transacted_at": 1759233600
                },
                {
                    "id": "TRN-5c4bd889-1cf2-4112-8da3-b2c844f98e2a",
                    "posted": 1759233600,
                    "amount": "-3.33",
                    "description": "FEES",
                    "payee": "Fees",
                    "memo": "",
                    "transacted_at": 1759233600
                },
                {
                    "id": "TRN-c49ed76a-7709-4726-81f3-b3d8efa1667c",
                    "posted": 1758888000,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1758888000
                },
                {
                    "id": "TRN-bf8791c8-9dc9-447a-b461-301cb03eccc6",
                    "posted": 1758888000,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1758888000
                },
                {
                    "id": "TRN-579b8fb4-b567-4d0c-bb6d-b4c841937bd7",
                    "posted": 1757678400,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1757678400
                },
                {
                    "id": "TRN-73d3de91-ca73-49be-a7f7-b2446bd8f838",
                    "posted": 1757678400,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1757678400
                },
                {
                    "id": "TRN-8cd55c81-59d1-48dd-818a-5111124b0fdc",
                    "posted": 1756468800,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1756468800
                },
                {
                    "id": "TRN-3078ee06-a235-4c3d-bca0-4671799e845f",
                    "posted": 1756468800,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1756468800
                },
                {
                    "id": "TRN-550afec0-2b2c-4ee9-b5c2-627b02a92d39",
                    "posted": 1755259200,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1755259200
                },
                {
                    "id": "TRN-5de55e21-97fa-42e5-bea0-9030489d5c02",
                    "posted": 1755259200,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1755259200
                },
                {
                    "id": "TRN-9a732a82-0463-4e9a-bd71-c6e3e7999902",
                    "posted": 1754049600,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1754049600
                },
                {
                    "id": "TRN-297830a4-cc48-4dbd-bcc6-84174fb8d823",
                    "posted": 1754049600,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1754049600
                },
                {
                    "id": "TRN-19c559b4-b69c-42e2-a092-e67c98d46bd8",
                    "posted": 1752840000,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1752840000
                },
                {
                    "id": "TRN-169130e1-7eef-4512-a62f-5e66b7526168",
                    "posted": 1752840000,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1752840000
                },
                {
                    "id": "TRN-13a795a3-9734-46ce-8a93-1daa3c71e368",
                    "posted": 1752235200,
                    "amount": "9.01",
                    "description": "EARNINGS - DIVIDENDS",
                    "payee": "Dividend",
                    "memo": "",
                    "transacted_at": 1752235200
                },
                {
                    "id": "TRN-0d58bdd6-f43a-4a15-8229-128ac2f7f059",
                    "posted": 1752235200,
                    "amount": "4.50",
                    "description": "EARNINGS - DIVIDENDS",
                    "payee": "Dividend",
                    "memo": "",
                    "transacted_at": 1752235200
                },
                {
                    "id": "TRN-3835e412-0124-4974-97ea-e819c5c86c99",
                    "posted": 1751544000,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1751544000
                },
                {
                    "id": "TRN-a1fa7257-2e94-4620-802b-d46151c945b8",
                    "posted": 1751544000,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1751544000
                },
                {
                    "id": "TRN-8c17c2aa-df07-4aee-8abb-09a46c9156b4",
                    "posted": 1751284800,
                    "amount": "0.12",
                    "description": "Exchange",
                    "payee": "Exchange",
                    "memo": "",
                    "transacted_at": 1751284800
                },
                {
                    "id": "TRN-c8adfc7b-cec8-4ab0-a8a7-a863126bb42a",
                    "posted": 1751284800,
                    "amount": "0.24",
                    "description": "Exchange",
                    "payee": "Exchange",
                    "memo": "",
                    "transacted_at": 1751284800
                },
                {
                    "id": "TRN-44b5017f-d9c5-4ce6-a43b-f8cfc5380e66",
                    "posted": 1751284800,
                    "amount": "-1.67",
                    "description": "FEES",
                    "payee": "Fees",
                    "memo": "",
                    "transacted_at": 1751284800
                },
                {
                    "id": "TRN-c8e28f7f-a6b9-433e-8918-e24efa74ab0f",
                    "posted": 1751284800,
                    "amount": "-3.33",
                    "description": "FEES",
                    "payee": "Fees",
                    "memo": "",
                    "transacted_at": 1751284800
                },
                {
                    "id": "TRN-4081a605-def8-49ae-a39e-79d007c7b6cb",
                    "posted": 1751284800,
                    "amount": "-0.07",
                    "description": "FEES",
                    "payee": "Fees",
                    "memo": "",
                    "transacted_at": 1751284800
                },
                {
                    "id": "TRN-51feac00-a8e2-46f4-a7db-40e88607e1ce",
                    "posted": 1751284800,
                    "amount": "-0.03",
                    "description": "FEES",
                    "payee": "Fees",
                    "memo": "",
                    "transacted_at": 1751284800
                },
                {
                    "id": "TRN-1b1d5fbc-b0ea-4f82-8fe2-2ea3dd402114",
                    "posted": 1750420800,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1750420800
                },
                {
                    "id": "TRN-ee6f475c-a34f-416c-b308-b03fca445bab",
                    "posted": 1750420800,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1750420800
                },
                {
                    "id": "TRN-52ca2a1b-518d-41cd-8e22-0766d08eba60",
                    "posted": 1749211200,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1749211200
                },
                {
                    "id": "TRN-49f3a0bd-8122-474b-9c3d-5cd7c0d60f4c",
                    "posted": 1749211200,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1749211200
                },
                {
                    "id": "TRN-ec004bed-f28a-473d-a8cd-9eb37f01ea8f",
                    "posted": 1748001600,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1748001600
                },
                {
                    "id": "TRN-930e109b-bbd8-43f1-ba1c-ea7383ec57b8",
                    "posted": 1748001600,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1748001600
                },
                {
                    "id": "TRN-21142f9b-5d04-4479-a48d-2bb51d9be92d",
                    "posted": 1746792000,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1746792000
                },
                {
                    "id": "TRN-e3947185-6a47-45cf-a2a7-b0c07ba72599",
                    "posted": 1746792000,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1746792000
                },
                {
                    "id": "TRN-160b2d38-572f-4a80-996a-460ed28b2beb",
                    "posted": 1745582400,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1745582400
                },
                {
                    "id": "TRN-c10cd46a-71b8-4724-a8a3-abff0892ed99",
                    "posted": 1745582400,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1745582400
                },
                {
                    "id": "TRN-ff093724-557e-49e6-8ac2-2818726768b2",
                    "posted": 1744372800,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1744372800
                },
                {
                    "id": "TRN-1ac6ff10-eefa-4f18-ab29-9a2043f0b031",
                    "posted": 1744372800,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1744372800
                },
                {
                    "id": "TRN-6b095b18-171b-4a07-817c-65540c1d1c89",
                    "posted": 1743768000,
                    "amount": "3.19",
                    "description": "EARNINGS - DIVIDENDS",
                    "payee": "Dividend",
                    "memo": "",
                    "transacted_at": 1743768000
                },
                {
                    "id": "TRN-1383bece-0846-4c83-ad6a-d8e7f8a1f0fa",
                    "posted": 1743768000,
                    "amount": "1.59",
                    "description": "EARNINGS - DIVIDENDS",
                    "payee": "Dividend",
                    "memo": "",
                    "transacted_at": 1743768000
                },
                {
                    "id": "TRN-b6a0cf74-b873-4c4b-a1b7-7a00a2cd81cc",
                    "posted": 1743422400,
                    "amount": "0.01",
                    "description": "Exchange",
                    "payee": "Exchange",
                    "memo": "",
                    "transacted_at": 1743422400
                },
                {
                    "id": "TRN-3e4a6dd6-c3f2-4970-90a3-aab284f1732f",
                    "posted": 1743422400,
                    "amount": "-3.33",
                    "description": "FEES",
                    "payee": "Fees",
                    "memo": "",
                    "transacted_at": 1743422400
                },
                {
                    "id": "TRN-9252fd07-276c-43ac-ac60-85892d2ac10c",
                    "posted": 1743422400,
                    "amount": "-1.67",
                    "description": "FEES",
                    "payee": "Fees",
                    "memo": "",
                    "transacted_at": 1743422400
                },
                {
                    "id": "TRN-e3f546e8-3b1e-4b6e-8b14-0840184f5ab5",
                    "posted": 1743422400,
                    "amount": "0.14",
                    "description": "Exchange",
                    "payee": "Exchange",
                    "memo": "",
                    "transacted_at": 1743422400
                },
                {
                    "id": "TRN-f0bee951-0f61-4fd6-945c-482a1b0a1793",
                    "posted": 1743422400,
                    "amount": "0.07",
                    "description": "Exchange",
                    "payee": "Exchange",
                    "memo": "",
                    "transacted_at": 1743422400
                },
                {
                    "id": "TRN-3e569cbd-bc7e-47c5-9662-60bedec33242",
                    "posted": 1743422400,
                    "amount": "-0.03",
                    "description": "FEES",
                    "payee": "Fees",
                    "memo": "",
                    "transacted_at": 1743422400
                },
                {
                    "id": "TRN-aff50c08-840d-4514-9475-48f7f4f89921",
                    "posted": 1743422400,
                    "amount": "0.01",
                    "description": "Exchange",
                    "payee": "Exchange",
                    "memo": "",
                    "transacted_at": 1743422400
                },
                {
                    "id": "TRN-ec7f0166-788b-4069-b444-84281a6f1ec1",
                    "posted": 1743422400,
                    "amount": "-0.01",
                    "description": "FEES",
                    "payee": "Fees",
                    "memo": "",
                    "transacted_at": 1743422400
                },
                {
                    "id": "TRN-2c3e13e8-c78f-4e24-a26c-48d41b6a84e6",
                    "posted": 1743163200,
                    "amount": "242.31",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1743163200
                },
                {
                    "id": "TRN-dfbf7bc8-18f2-4c8e-b73d-12dca630edd4",
                    "posted": 1743163200,
                    "amount": "121.15",
                    "description": "CONTRIBUTION",
                    "payee": "Contribution",
                    "memo": "",
                    "transacted_at": 1743163200
                }
            ],
            "holdings": [
                {
                    "id": "HOL-235f7e91-34e3-4875-a689-2c841e201277",
                    "created": 1750127784,
                    "currency": "USD",
                    "cost_basis": "0.00",
                    "description": "Fidelity 500 Index Fund",
                    "market_value": "7521.08",
                    "purchase_price": "0.00",
                    "shares": "32.12",
                    "symbol": "FXAIX"
                }
            ]
        }
    ]
}
`
