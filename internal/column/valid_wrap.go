package column

import "fmt"

func flattenColErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("column rejected")
}
