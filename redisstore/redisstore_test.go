// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package redisstore_test

import (
	"testing"

	"github.com/DiheMoe/ZerinoBot/redisstore"
)

func TestNewPanicsOnNilClient(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("New(nil) did not panic")
		}
	}()
	redisstore.New(nil)
}
