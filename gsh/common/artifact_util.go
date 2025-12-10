package common

import (
	"bytes"
	"fmt"
	"gsh/config"
	"io"
	"net/http"
	"net/url"
	"time"
)

func ImportResource(resource *url.URL) ([]byte, error) {
	client := &http.Client{}
	req, err := http.NewRequest("GET", resource.String(), nil)
	if err != nil {
		fmt.Println("Error:", err)
		return nil, err
	}
	//req.Header.Set("Authorization", getAuthHeader())
	req.SetBasicAuth(config.Username, config.Password)
	// Send GET request
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error while GETing:", err)
		return nil, err
	}
	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error:", err)
		return nil, err
	}
	defer resp.Body.Close()
	return body, nil
}

func ExportResource(resource *url.URL, blob []byte) error {
	client := &http.Client{}
	req, err := http.NewRequest("PUT", resource.String(), bytes.NewReader(blob))
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.SetBasicAuth(config.Username, config.Password)
	//	req.Header.Set("Authorization", getAuthHeader())
	// Send PUT request
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error while PUTing:", err)
		return err
	}
	defer resp.Body.Close()
	// read response body for diagnostics
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("PUT failed: %s: %s", resp.Status, string(body))
	}
	return nil
}

func DeleteResource(resource *url.URL) error {
	client := &http.Client{Timeout: 15 * time.Second}

	req, err := http.NewRequest("DELETE", resource.String(), nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	req.SetBasicAuth(config.Username, config.Password)
	// add headers if needed, e.g. req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("doing request: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body) // read for diagnostics; ignore read error in this example

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("DELETE failed: %s: %s", resp.Status, string(body))
	}

	return nil
}

func ResourceExist(resource *url.URL) bool {
	client := &http.Client{}
	req, err := http.NewRequest("GET", resource.String(), nil)
	if err != nil {
		return false
	}
	req.SetBasicAuth(config.Username, config.Password)
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false
	}
	return true
}
