package message

import (
	"fmt"
	"testing"
	"time"
)

func TestTimer(t *testing.T) {
	t.Run("ttt", Ttt)
}
func Ttt(t *testing.T) {
	timer := time.NewTicker(5 * time.Second)
	defer timer.Stop()
	fmt.Println(1)

	//for range timer.C {
	//	t.Logf("1")
	//}
	for {
		select {
		case <-timer.C:
			t.Logf("1")
		}
	}

	//for {
	//	select {
	//	case <-timer.C:
	//		t.Logf("timer")
	//	default:
	//		time.Sleep(1 * time.Second)
	//		t.Logf("default")
	//
	//	}
	//}

}
