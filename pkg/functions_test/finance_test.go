// Copyright © 2024 JR team
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package functions_test

import (
	"encoding/hex"
	"regexp"
	"testing"

	"github.com/jrnd-io/jr/pkg/functions"
)

type cardTestcase struct {
	card string
}

var cards = []cardTestcase{
	{`37144963539843`},
	{`3056930902590`},
	{`601111111111111`},
	{`353011133330000`},
	{`555555555555444`},
	{`411111111111111`},
	{`7992739871`},
}

var luhnCheck = []string{"1", "4", "7", "0", "4", "1", "3"}

var cusips = []cardTestcase{
	{`252IXRF6`},
	{`929WRP5E`},
	{`93114210`},
	{`03783310`},
	{`17275R10`},
	{`38259P50`},
	{`59491810`},
	{`68389X10`},
}

var cusipCheck = []string{"2", "9", "3", "0", "2", "8", "4", "5"}

func TestLuhn(t *testing.T) {
	for i, test := range cards {
		d := functions.LuhnCheckDigit(test.card)
		if d != luhnCheck[i] {
			t.Error("Luhn digit for", test.card, " is not right, it's ", d, " should be ", luhnCheck[i])
		}
	}
}

func TestCusip(t *testing.T) {
	for i, test := range cusips {
		d := functions.CusipCheckDigit(test.card)
		if d != cusipCheck[i] {
			t.Error("Cusip digit for", test.card, " is not right, it's ", d, " should be ", cusipCheck[i])
		}
	}
}

func TestSedol(t *testing.T) {
	sedol := "026349"
	check := functions.SedolCheckDigit(sedol)
	if check != "4" {
		t.Error("Cusip digit for", sedol, " is not right, it's ", check, " should be ", "4")
	}
}

func TestNanoAddress(t *testing.T) {
	// Nano's genesis account, and a key whose first byte is zero
	vectors := map[string]string{
		"e89208dd038fbb269987689621d52292ae9c35941a7484756ecced92a65093ba": "nano_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3",
		"000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f": "nano_11131a3ia3a81w61k4id3i8iw5ri46b3871o4rdji8at5eg3t9izij86w3hz",
	}
	for key, address := range vectors {
		k, _ := hex.DecodeString(key)
		if got := functions.NanoAddress(k); got != address {
			t.Errorf("NanoAddress(%s) = %s, want %s", key, got, address)
		}
	}
}

func TestNano(t *testing.T) {
	shape := regexp.MustCompile(`^nano_[13][13-9a-km-uw-z]{59}$`)
	for i := 0; i < 100; i++ {
		address := functions.Nano()
		if !shape.MatchString(address) {
			t.Errorf("Nano() = %s, not a Nano address", address)
		}
	}
}
