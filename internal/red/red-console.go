package red

import "fmt"

type Emitter struct {
}

func (m Emitter) Send(a int) {
	fmt.Println(a)
}
