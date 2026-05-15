package tau

import (
	"crypto/rand"
	"fmt"
	"math/big"
	math_rand "math/rand"
	"strconv"
	"strings"
	"time"
)

func DateDB(data string) (string, error) {
	tm, err := time.Parse("02/01/2006", data)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d-%02d-%02d", tm.Year(), tm.Month(), tm.Day()), nil
}

func MoneyDB(m string) (float64, error) {
	m = strings.Replace(strings.ReplaceAll(strings.ReplaceAll(m, " ", ""), ".", ""), ",", ".", 1)
	f, err := strconv.ParseFloat(m, 64)
	if err != nil {
		return 0, err
	}
	return f, nil
}

func FormatAtividade(numero string) string {
	if len(numero) == 16 {
		return numero[0:2] + "." + numero[2:4] + "." + numero[4:6] + "." + numero[6:9] + "." +
			numero[9:11] + "." + numero[11:13] + "." + numero[13:16]
	}
	return numero
}

func RandString(n int) string {
	const letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	const l = int64(len(letters))

	var idx int
	ret := ""
	for i := 0; i < n; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(l))
		if err != nil {
			idx = math_rand.Intn(int(l))
		} else {
			idx = int(num.Int64())
		}
		ret += string(letters[idx])
	}

	return ret
}

func RandInt(min int, max int) int {
	num, err := rand.Int(rand.Reader, big.NewInt(int64(max-min)))
	if err != nil {
		return math_rand.Intn(max-min) + min
	}
	return min + int(num.Int64())
}

func DiffDays(date string) (int, error) {
	d1, err := time.Parse("2006-01-02", date)
	if err != nil {
		return 0, err
	}

	d2 := time.Now()
	diff := d1.Sub(d2)

	return int(diff.Hours() / 24), nil
}

func Month() int {
	now := time.Now()
	r, _ := strconv.Atoi(now.Format("200601"))
	return r
}
