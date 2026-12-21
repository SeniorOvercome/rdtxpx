// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package store_test

import (
	"testing"

	"github.com/DiheMoe/ZerinoBot/store"
	"github.com/DiheMoe/ZerinoBot/store/storetest"
)

func TestWithPrefixContract(t *testing.T) {
	storetest.Run(t, func(*testing.T) store.Store { return store.WithPrefix(store.NewMemory(), "p:") })
}
