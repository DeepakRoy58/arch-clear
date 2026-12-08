//go:build e2e

// Command e2e serves the real api.Service over http for headless browser tests.
// It is excluded from release builds by the e2e build tag.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"

	"arch-clear/internal/api"
	"arch-clear/internal/guard"
	"arch-clear/internal/plan"
)

type request struct {
	Method string            `json:"method"`
	Args   []json.RawMessage `json:"args"`
}

type response struct {
	Result json.RawMessage `json:"result,omitempty"`
	Error  string          `json:"error,omitempty"`
}

var allowed = map[string]bool{
	"DemoMode": true, "FrontendReady": true, "Scan": true,
	"PreviewCleanup": true, "ExecuteCleanup": true,
	"Applications": true, "Packages": true, "SystemStatus": true,
	"AnalyzeHome": true, "AnalyzeFolder": true, "AnalyzeProgress": true, "History": true, "Places": true, "CancelAnalyze": true, "FolderMtime": true,
	"Settings": true, "SaveSettings": true, "ResetSettings": true, "ClearHistory": true,
	"HealthReport": true, "InstallDesktopEntry": true, "OpenStateFolder": true,
	"StateInfo": true, "License": true, "BuildInfo": true, "SandboxPath": true, "OpenPath": true,
	"PreviewPackageRemoval": true, "ExecutePackageRemoval": true, "PickFolder": true,
}

func main() {
	setup := flag.Bool("setup-sandbox", false, "create a sandbox with six cache folders and print its json")
	flag.Parse()
	if *setup {
		if err := createSandbox(); err != nil {
			log.Fatal(err)
		}
		return
	}

	override := os.Getenv("ARCH_CLEAR_HOME")
	root, err := guard.SandboxHome(override)
	if err != nil {
		log.Fatalf("e2e server refuses ARCH_CLEAR_HOME: %v", err)
	}
	if err := os.Setenv("HOME", root); err != nil {
		log.Fatal(err)
	}

	tokenBytes := make([]byte, 16)
	if _, err := rand.Read(tokenBytes); err != nil {
		log.Fatal(err)
	}
	token := hex.EncodeToString(tokenBytes)

	service := api.NewService(nil)
	service.SetFolderPicker(func() (string, error) { return filepath.Join(root, ".cache"), nil })
	handler := http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		writer.Header().Set("Access-Control-Allow-Origin", "*")
		writer.Header().Set("Access-Control-Allow-Headers", "X-Arch-Token, Content-Type")
		writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		if req.Method == http.MethodOptions {
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		if req.Header.Get("X-Arch-Token") != token {
			http.Error(writer, "forbidden", http.StatusForbidden)
			return
		}
		if req.URL.Path != "/rpc" || req.Method != http.MethodPost {
			http.NotFound(writer, req)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		var call request
		if err := json.NewDecoder(req.Body).Decode(&call); err != nil {
			json.NewEncoder(writer).Encode(response{Error: "bad request"})
			return
		}
		result, err := dispatch(service, call)
		if err != nil {
			json.NewEncoder(writer).Encode(response{Error: err.Error()})
			return
		}
		json.NewEncoder(writer).Encode(response{Result: result})
	})

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("bridge %d %s\n", listener.Addr().(*net.TCPAddr).Port, token)
	os.Stdout.Sync()
	server := &http.Server{Handler: handler}
	log.Fatal(server.Serve(listener))
}

func dispatch(service *api.Service, call request) (json.RawMessage, error) {
	if !allowed[call.Method] {
		return nil, fmt.Errorf("method %s is not exposed", call.Method)
	}
	method := reflect.ValueOf(service).MethodByName(call.Method)
	if !method.IsValid() {
		return nil, fmt.Errorf("method %s is missing", call.Method)
	}
	if method.Type().NumIn() != len(call.Args) {
		return nil, fmt.Errorf("method %s wants %d arguments", call.Method, method.Type().NumIn())
	}
	inputs := make([]reflect.Value, len(call.Args))
	for index, raw := range call.Args {
		target := reflect.New(method.Type().In(index))
		if err := json.Unmarshal(raw, target.Interface()); err != nil {
			return nil, fmt.Errorf("argument %d: %w", index, err)
		}
		inputs[index] = target.Elem()
	}
	outputs := method.Call(inputs)
	if len(outputs) == 0 {
		return json.RawMessage("null"), nil
	}
	if last := outputs[len(outputs)-1]; last.Type().Implements(reflect.TypeOf((*error)(nil)).Elem()) && !last.IsNil() {
		return nil, last.Interface().(error)
	}
	if len(outputs) == 1 {
		return json.Marshal(outputs[0].Interface())
	}
	return json.Marshal(outputs[0].Interface())
}

func createSandbox() error {
	root, err := os.MkdirTemp("", "arch-clear-e2e-")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, ".arch-clear-sandbox"), nil, 0o600); err != nil {
		return err
	}
	cache := filepath.Join(root, ".cache", "chromium", "Default", "Cache")
	if err := os.MkdirAll(cache, 0o700); err != nil {
		return err
	}
	type folder struct {
		Path string `json:"path"`
		Size int64  `json:"size"`
	}
	folders := make([]folder, 0, 6)
	for index, size := range []int64{1024, 2048, 3072, 4096, 5120, 6144} {
		path := filepath.Join(cache, fmt.Sprintf("cache-%d.bin", index))
		if err := os.WriteFile(path, make([]byte, size), 0o600); err != nil {
			return err
		}
		folders = append(folders, folder{Path: path, Size: size})
	}
	payload := struct {
		Home    string   `json:"home"`
		Folders []folder `json:"folders"`
	}{Home: root, Folders: folders}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

var _ = plan.Item{}
