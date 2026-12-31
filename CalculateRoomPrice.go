package main

func CalculateRoomPrice(roomType string, nights int, personCount int) (price int, finalPrice int, tax float64) {
	switch roomType {
	case "standard":
		price = nights * 140000 * personCount
	case "suit":
		price = nights * 350000 * personCount
	case "double":
		price = nights * 220000 * personCount

	}
	tax = float64(price) * 0.09
	finalPrice = price + int(tax)
	return
}
