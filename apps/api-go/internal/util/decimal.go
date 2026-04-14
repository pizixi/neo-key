package util

import "github.com/shopspring/decimal"

func InitDecimalJSON() {
	decimal.MarshalJSONWithoutQuotes = true
}
