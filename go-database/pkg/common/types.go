package common

import "fmt"

type Size string

const (
	Large  Size = "Large"
	Medium Size = "Medium"
	Small  Size = "Small"
)

func Type() {
	data1 := "Large"

	if Size(data1) == Large {
		fmt.Println("data is Large")
	}

	var data2 any = "Large"

	convertedData, ok := data2.(string)

	if ok && Size(convertedData) == Large {
		fmt.Println("data is Large")
	}
}
