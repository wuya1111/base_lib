// mypackage/mypackage_test.go
package mypackage_test

import (
	"testing"

	"github.com/base_lib/base_lib/z_base/ljlog"
	// "github.com/base_lib/base_lib/z_base/ljlog"
)

func TestHello(t *testing.T) {
	ljlog.Log("mypackage", "hello")

}
