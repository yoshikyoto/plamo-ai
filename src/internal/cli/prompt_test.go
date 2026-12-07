package cli

import (
	"strings"
	"testing"
)

// TestParseOptions はコマンドライン引数のオプション解析とバリデーションを確認します。
func TestParseOptions(t *testing.T) {
	tests := []struct {
		name           string
		arguments      []string
		want           Options
		wantError      bool
		wantErrContain string
	}{
		{
			name:      "no arguments starts interactive mode",
			arguments: nil,
			want:      Options{},
		},
		{
			name:      "prompt only",
			arguments: []string{"こんにちは"},
			want:      Options{Prompt: "こんにちは"},
		},
		{
			name:      "long model flag with separate value",
			arguments: []string{"--model", "plamo-2.1-prime", "こんにちは"},
			want:      Options{ModelID: "plamo-2.1-prime", Prompt: "こんにちは"},
		},
		{
			name:      "long model flag with equals value",
			arguments: []string{"--model=plamo-2.1-prime", "こんにちは"},
			want:      Options{ModelID: "plamo-2.1-prime", Prompt: "こんにちは"},
		},
		{
			name:      "short model flag with separate value",
			arguments: []string{"-m", "plamo-2.1-prime", "こんにちは"},
			want:      Options{ModelID: "plamo-2.1-prime", Prompt: "こんにちは"},
		},
		{
			name:      "short model flag with equals value",
			arguments: []string{"-m=plamo-2.1-prime", "こんにちは"},
			want:      Options{ModelID: "plamo-2.1-prime", Prompt: "こんにちは"},
		},
		{
			name:      "double dash allows prompt starting with hyphen",
			arguments: []string{"--model", "plamo-2.1-prime", "--", "-こんにちは"},
			want:      Options{ModelID: "plamo-2.1-prime", Prompt: "-こんにちは"},
		},
		{
			name:           "rejects model flag without prompt",
			arguments:      []string{"--model", "plamo-2.1-prime"},
			wantError:      true,
			wantErrContain: "単発実行",
		},
		{
			name:           "rejects short model flag without prompt",
			arguments:      []string{"-m", "plamo-2.1-prime"},
			wantError:      true,
			wantErrContain: "単発実行",
		},
		{
			name:      "rejects missing value for model flag",
			arguments: []string{"--model"},
			wantError: true,
		},
		{
			name:           "rejects empty model value",
			arguments:      []string{"--model", "", "こんにちは"},
			wantError:      true,
			wantErrContain: "--model にはモデル ID を指定してください",
		},
		{
			name:           "rejects whitespace model value",
			arguments:      []string{"-m", "   ", "こんにちは"},
			wantError:      true,
			wantErrContain: "--model にはモデル ID を指定してください",
		},
		{
			name:      "rejects unknown flag",
			arguments: []string{"--unknown", "こんにちは"},
			wantError: true,
		},
		{
			name:      "rejects model flag placed after prompt",
			arguments: []string{"こんにちは", "--model", "plamo-2.1-prime"},
			wantError: true,
		},
		{
			name:           "rejects empty prompt with model flag",
			arguments:      []string{"--model", "plamo-2.1-prime", ""},
			wantError:      true,
			wantErrContain: "プロンプトを入力してください",
		},
		{
			name:           "rejects multiple prompts with model flag",
			arguments:      []string{"--model", "plamo-2.1-prime", "こんにちは", "世界"},
			wantError:      true,
			wantErrContain: `plamo "こんにちは 世界"`,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := ParseOptions(testCase.arguments)
			if testCase.wantError {
				if err == nil {
					t.Fatalf("ParseOptions(%v) error = nil, want error", testCase.arguments)
				}
				if testCase.wantErrContain != "" && !strings.Contains(err.Error(), testCase.wantErrContain) {
					t.Errorf("ParseOptions(%v) error = %q, want substring %q", testCase.arguments, err.Error(), testCase.wantErrContain)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseOptions(%v) error = %v, want nil", testCase.arguments, err)
			}
			if got != testCase.want {
				t.Errorf("ParseOptions(%v) = %+v, want %+v", testCase.arguments, got, testCase.want)
			}
		})
	}
}
