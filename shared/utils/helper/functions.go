package helper

func IndexOf(slice []string, value interface{}) int {
	for i, v := range slice {
		if v == value {
			return i
		}
	}
	return -1 // not found
}
