package common

import "testing"

func TestFindNextAvailableName(t *testing.T) {
	tests := []struct {
		testId        string
		names         []string
		name          string
		suffix        string
		expectedName  string
		expectedError string
	}{
		{
			testId:        "names with two names",
			names:         []string{"name1", "name2", "name1 (copy 2)", "name1 (copy 1)", "name2 (copy 1)"},
			name:          "name1",
			suffix:        " (copy %d)",
			expectedName:  "name1 (copy 3)",
			expectedError: "",
		},
		{
			testId:        "empty name",
			names:         []string{"name1"},
			name:          "",
			suffix:        " (copy %d)",
			expectedName:  "",
			expectedError: "name from is empty",
		},
		{
			testId:        "empty names",
			names:         nil,
			name:          "name1",
			suffix:        " (copy %d)",
			expectedName:  "",
			expectedError: "names array is empty",
		},
		{
			testId:        "empty suffix",
			names:         []string{"name1"},
			name:          "name1",
			suffix:        "",
			expectedName:  "",
			expectedError: "Suffix is empty",
		},
		{
			testId:        "no formatter in suffix",
			names:         []string{"name1"},
			name:          "name1",
			suffix:        " (copy )",
			expectedName:  "",
			expectedError: "Suffix does not contain %d formatter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.testId, func(t *testing.T) {
			actualName, err := FindNextAvailableName(tt.names, tt.name, tt.suffix)
			if tt.expectedError != "" {
				if err == nil {
					t.Fatalf("FindNextAvailableName(%v, %q, %q) = %q; want %q", tt.names, tt.name, tt.suffix, "", tt.expectedError)
				} else if err.Error() != tt.expectedError {
					t.Fatalf("FindNextAvailableName(%v, %q, %q) = %q; want %q", tt.names, tt.name, tt.suffix, err.Error(), tt.expectedError)
				}
			} else if actualName != tt.expectedName {
				t.Fatalf("FindNextAvailableName(%v, %q, %q) = %q; want %q", tt.names, tt.name, tt.suffix, actualName, tt.expectedName)
			}
		})
	}
}
