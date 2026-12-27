package runtimeexec

import "testing"

func TestUnitResolveRuntimeMode(t *testing.T) {
	tests := []struct {
		name    string
		envVars map[string]string
		want    string
		wantErr bool
	}{
		{
			name:    "defaults to native when empty",
			envVars: map[string]string{},
			want:    RuntimeNative,
		},
		{
			name:    "accepts node runtime",
			envVars: map[string]string{MetaRuntimeKey: RuntimeNode},
			want:    RuntimeNode,
		},
		{
			name:    "normalizes casing and spaces",
			envVars: map[string]string{MetaRuntimeKey: "  NODE  "},
			want:    RuntimeNode,
		},
		{
			name:    "rejects unsupported runtime",
			envVars: map[string]string{MetaRuntimeKey: "bun"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolveRuntimeMode(tt.envVars)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ResolveRuntimeMode() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got != tt.want {
				t.Fatalf("ResolveRuntimeMode() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUnitBuildCommand(t *testing.T) {
	tests := []struct {
		name        string
		runtimeMode string
		artifact    string
		inputArg    string
		wantCmd     string
		wantArgs    []string
		wantErr     bool
	}{
		{
			name:        "native with input",
			runtimeMode: RuntimeNative,
			artifact:    "/tmp/artifact",
			inputArg:    "/tmp/input.json",
			wantCmd:     "/tmp/artifact",
			wantArgs:    []string{"/tmp/input.json"},
		},
		{
			name:        "native without input",
			runtimeMode: RuntimeNative,
			artifact:    "/tmp/artifact",
			wantCmd:     "/tmp/artifact",
			wantArgs:    []string{},
		},
		{
			name:        "node with input",
			runtimeMode: RuntimeNode,
			artifact:    "/tmp/function.js",
			inputArg:    "/tmp/input.json",
			wantCmd:     "node",
			wantArgs:    []string{"/tmp/function.js", "/tmp/input.json"},
		},
		{
			name:        "node without input",
			runtimeMode: RuntimeNode,
			artifact:    "/tmp/function.js",
			wantCmd:     "node",
			wantArgs:    []string{"/tmp/function.js"},
		},
		{
			name:        "unsupported runtime",
			runtimeMode: "bun",
			artifact:    "/tmp/function.js",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotCmd, gotArgs, err := BuildCommand(tt.runtimeMode, tt.artifact, tt.inputArg)
			if (err != nil) != tt.wantErr {
				t.Fatalf("BuildCommand() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if gotCmd != tt.wantCmd {
				t.Fatalf("BuildCommand() cmd = %q, want %q", gotCmd, tt.wantCmd)
			}
			if len(gotArgs) != len(tt.wantArgs) {
				t.Fatalf("BuildCommand() args len = %d, want %d", len(gotArgs), len(tt.wantArgs))
			}
			for i := range gotArgs {
				if gotArgs[i] != tt.wantArgs[i] {
					t.Fatalf("BuildCommand() args[%d] = %q, want %q", i, gotArgs[i], tt.wantArgs[i])
				}
			}
		})
	}
}

func TestUnitRequiresNativeBinaryValidation(t *testing.T) {
	if !RequiresNativeBinaryValidation(RuntimeNative) {
		t.Fatal("expected native runtime to require binary validation")
	}
	if RequiresNativeBinaryValidation(RuntimeNode) {
		t.Fatal("expected node runtime to skip native binary validation")
	}
}
