package ids

import "crypto/rand"

const alphabet = "0123456789abcdefghjkmnpqrstvwxyz"

func New(prefix string) string {
	raw := make([]byte, 10)
	if _, err := rand.Read(raw); err != nil {
		panic(err)
	}
	for i := range raw {
		raw[i] = alphabet[raw[i]&31]
	}
	return prefix + "_" + string(raw)
}
