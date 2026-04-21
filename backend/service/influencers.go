package service

import "eth-sweeper/model"

var influencerList = []model.Influencer{
	{
		Name:        "Vitalik Buterin",
		Description: "Ethereum co-founder",
		Wallets: []model.InfluencerWallet{
			{Address: "0xd8da6bf26964af9d7eed9e03e53415d37aa96045", Chain: "ethereum", Label: "Main Wallet"},
		},
		XURL: "https://x.com/VitalikButerin",
	},
	{
		Name:        "CZ (Binance)",
		Description: "Binance founder",
		Wallets: []model.InfluencerWallet{
			{Address: "0xf977814e90da44bfa03b6295a0616a897441acec", Chain: "ethereum", Label: "Binance Wallet"},
		},
		XURL: "https://x.com/caborracho",
	},
	{
		Name:        "Justin Sun",
		Description: "TRON founder",
		Wallets: []model.InfluencerWallet{
			{Address: "0x3ddfa8ec3052539b6c9549f12cea2c295cff5296", Chain: "ethereum", Label: "Main Wallet"},
		},
		XURL: "https://x.com/justinsuntron",
	},
	{
		Name:        "Trump (WLFI)",
		Description: "World Liberty Financial",
		Wallets: []model.InfluencerWallet{
			{Address: "0x5a52e96bacdabb82fd05763e25335261b270efcb", Chain: "ethereum", Label: "WLFI Wallet"},
		},
		XURL: "https://x.com/realDonaldTrump",
	},
	{
		Name:        "Elon Musk",
		Description: "Tesla / SpaceX CEO",
		Wallets:     []model.InfluencerWallet{},
		XURL:        "https://x.com/elonmusk",
	},
	{
		Name:        "Binance",
		Description: "Binance Hot Wallet",
		Wallets: []model.InfluencerWallet{
			{Address: "0x28c6c06298d514db089934071355e5743bf21d60", Chain: "ethereum", Label: "Hot Wallet 1"},
			{Address: "0x21a31ee1afc51d94c2efccaa2092ad1028285549", Chain: "ethereum", Label: "Hot Wallet 2"},
		},
		XURL: "https://x.com/binance",
	},
	{
		Name:        "Wintermute",
		Description: "Market maker",
		Wallets: []model.InfluencerWallet{
			{Address: "0x0000000006694382e43ce1357460321060355283", Chain: "ethereum", Label: "Trading"},
		},
		XURL: "https://x.com/wintermute_t",
	},
}

func GetInfluencers() []model.Influencer {
	return influencerList
}
