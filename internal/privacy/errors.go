package privacy

import "strings"

// IsKAnonymityError 判断错误是否为 k-匿名违规
func IsKAnonymityError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "k-anonymity")
}
