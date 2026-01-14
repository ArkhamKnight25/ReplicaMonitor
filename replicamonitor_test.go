

package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ArkhamKnight25/replicamonitor/collector"
)

// bin stores information about path of executable and attached port
type bin struct {
	path string
	port int
}

// TestBin builds, runs and tests binary.
func TestBin(t *testing.T) {
	var err error
	binName := "replicamonitor"
	binFile := binName
	if runtime.GOOS == "windows" {
		binFile += ".exe"
	}

	binDir, err := os.MkdirTemp("", binName+"-test-bindir-")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		err := os.RemoveAll(binDir)
		if err != nil {
			t.Fatal(err)
		}
	}()

	importpath := "github.com/prometheus/common"
	path := binDir + "/" + binFile
	xVariables := map[string]string{
		importpath + "/version.Version":  "gotest-version",
		importpath + "/version.Branch":   "gotest-branch",
		importpath + "/version.Revision": "gotest-revision",
	}
	var ldflags []string
	for x, value := range xVariables {
		ldflags = append(ldflags, fmt.Sprintf("-X %s=%s", x, value))
	}
	cmd := exec.Command(
		"go",
		"build",
		"-o",
		path,
		"-ldflags",
		strings.Join(ldflags, " "),
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		t.Fatalf("Failed to build: %s", err)
	}

	tests := []func(*testing.T, bin){
		testLanding,
		testProbe,
	}

	portStart := 56000
	t.Run(binName, func(t *testing.T) {
		for _, f := range tests {
			fName := runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name()
			portStart++
			data := bin{
				path: path,
				port: portStart,
			}
			t.Run(fName, func(t *testing.T) {
				t.Parallel()
				f(t, data)
			})
		}
	})
}

func testLanding(t *testing.T, data bin) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Run exporter.
	cmd := exec.CommandContext(
		ctx,
		data.path,
		"--web.listen-address", fmt.Sprintf(":%d", data.port),
		"--config.my-cnf=test_exporter.cnf",
	)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Wait()
	defer cmd.Process.Kill()

	// Get the main page.
	urlToGet := fmt.Sprintf("http://127.0.0.1:%d", data.port)
	body, err := waitForBody(urlToGet)
	if err != nil {
		t.Fatal(err)
	}
	got := string(body)

	for _, expected := range []string{
		"<title>ReplicaMonitor</title>",
		"<h1>ReplicaMonitor</h1>",
		"MySQL replication health checker with Prometheus metrics",
		`<li><a href="/metrics">Metrics</a></li>`,
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("landing page did not contain %q\n%s", expected, got)
		}
	}
}

func testProbe(t *testing.T, data bin) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Run exporter.
	cmd := exec.CommandContext(
		ctx,
		data.path,
		"--web.listen-address", fmt.Sprintf(":%d", data.port),
		"--config.my-cnf=test_exporter.cnf",
	)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Wait()
	defer cmd.Process.Kill()

	// Get the main page.
	urlToGet := fmt.Sprintf("http://127.0.0.1:%d/probe", data.port)
	body, err := waitForBody(urlToGet)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(string(body))

	expected := `target is required`

	if got != expected {
		t.Fatalf("got '%s' but expected '%s'", got, expected)
	}
}

// waitForBody is a helper function which makes http calls until http server is up
// and then returns body of the successful call.
func waitForBody(urlToGet string) (body []byte, err error) {
	tries := 60

	// Get data, but we need to wait a bit for http server.
	for i := 0; i <= tries; i++ {
		// Try to get web page.
		body, err = getBody(urlToGet)
		if err == nil {
			return body, err
		}

		time.Sleep(1 * time.Second)
	}

	return nil, fmt.Errorf("failed to GET %s after %d tries: %s", urlToGet, tries, err)
}

// getBody is a helper function which retrieves http body from given address.
func getBody(urlToGet string) ([]byte, error) {
	resp, err := http.Get(urlToGet)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

func Test_filterScrapers(t *testing.T) {
	type args struct {
		scrapers      []collector.Scraper
		collectParams []string
	}
	tests := []struct {
		name string
		args args
		want []collector.Scraper
	}{
		{
			"args_appears_in_collector",
			args{
				[]collector.Scraper{collector.ScrapeSlaveStatus{}},
				[]string{collector.ScrapeSlaveStatus{}.Name()},
			},
			[]collector.Scraper{
				collector.ScrapeSlaveStatus{},
			},
		},
		{
			"args_absent_in_collector",
			args{
				[]collector.Scraper{collector.ScrapeSlaveStatus{}},
				[]string{collector.ScrapeHeartbeat{}.Name()},
			},
			[]collector.Scraper{collector.ScrapeSlaveStatus{}},
		},
		{
			"respect_params",
			args{
				[]collector.Scraper{
					collector.ScrapeSlaveStatus{},
					collector.ScrapeHeartbeat{},
				},
				[]string{collector.ScrapeSlaveStatus{}.Name()},
			},
			[]collector.Scraper{
				collector.ScrapeSlaveStatus{},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterScrapers(tt.args.scrapers, tt.args.collectParams); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("filterScrapers() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_getScrapeTimeoutSeconds(t *testing.T) {
	type args struct {
		timeoutHeader string
		offset        float64
	}
	tests := []struct {
		name        string
		args        args
		wantTimeout float64
		wantErr     bool
	}{
		{
			"no_timeout_header",
			args{},
			0, false,
		},
		{
			"zero_timeout_header",
			args{
				timeoutHeader: "0",
			},
			0, false,
		},
		{
			"negative_timeout_header",
			args{
				timeoutHeader: "-5",
			},
			0, true,
		},
		{
			"offset_greater_than_timeout",
			args{
				timeoutHeader: "5",
				offset:        6,
			},
			0, true,
		},
		{
			"offset_equal_timeout",
			args{
				timeoutHeader: "5",
				offset:        5,
			},
			0, true,
		},
		{
			"offset_less_than_timeout",
			args{
				timeoutHeader: "5",
				offset:        1,
			},
			4, false,
		},
		{
			"no_offset",
			args{
				timeoutHeader: "5",
			},
			5, false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request, err := http.NewRequest(http.MethodGet, "", nil)
			if err != nil {
				t.Fatalf("unexpected error creating http request: %v", err)
			}
			request.Header.Set("X-Prometheus-Scrape-Timeout-Seconds", tt.args.timeoutHeader)

			timeout, err := getScrapeTimeoutSeconds(request, tt.args.offset)
			if err != nil && !tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}
			if err == nil && tt.wantErr {
				t.Fatal("expecting an error, got nil")
			}
			if timeout != tt.wantTimeout {
				t.Fatalf("unexpected timeout, got '%f' but expected '%f'", timeout, tt.wantTimeout)
			}
		})
	}
}
