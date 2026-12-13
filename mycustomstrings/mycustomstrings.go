package mycustomstrings

//import "strings"

func NegIndex(str_array []string, index int) (ret_str string) {
	var array_size int
	array_size = len(str_array)
	ret_str = str_array[array_size+index]
	return
}
