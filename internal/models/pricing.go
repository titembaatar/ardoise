package models

import (
	"strconv"
	"strings"
)

func ComputePrice(itemPrice int, price *int, priceMod *string) int {
	if priceMod != nil {
		mod := *priceMod
		if strings.HasPrefix(mod, "+") {
			add, err := strconv.Atoi(mod[1:])
			if err == nil {
				return itemPrice + add
			}
		}

		if strings.HasPrefix(mod, "*") {
			mul, err := strconv.Atoi(mod[1:])
			if err == nil {
				return itemPrice * mul
			}
		}
	}

	if price != nil {
		return *price
	}

	return itemPrice
}
