package main

func ror8(x byte, n uint) byte {
	n = n % 8
	return (x >> n) | (x << (8 - n))
}

func rol8(x byte, n uint) byte {
	n = n % 8
	return (x << n) | (x >> (8 - n))
}

func modifDecrypt(data []byte, secs uint8) {
	key := secs % 60

	for i := 0; i < len(data); i++ {
		ch := data[i]

		// inverse order of operations

		// 1. inverse last rol(2)
		ch = ror8(ch, 2)

		// 2. inverse (-secs) => +secs
		ch = ch + key

		// 3. inverse rol(2)
		ch = ror8(ch, 2)

		// 4. inverse (+5) => -5
		ch = ch - 5

		// 5. inverse rol(2)
		ch = ror8(ch, 2)

		data[i] = ch
	}
}

func modifInput(data []byte, secs uint64) {
	key := byte(secs % 60)

	for i := 0; i < len(data); i++ {
		ch := data[i]

		if ch < 32 || ch > 126 {
			continue
		}

		ch = rol8(ch, 2)
		ch += 5
		ch = rol8(ch, 2)
		ch -= key
		ch = rol8(ch, 2)

		data[i] = ch
	}
}
