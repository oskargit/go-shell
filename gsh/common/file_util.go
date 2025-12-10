package common

import "os"

func ReadFile(fileUrl string) ([]byte, error) {
	data, err := os.ReadFile(fileUrl)
	if err != nil {
		return nil, err
	}
	return data, nil
}
