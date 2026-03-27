package exfil

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// TryRenderPNG attempts to display PNG in the terminal (Kitty, chafa, or iTerm2/WezTerm OSC 1337).
func TryRenderPNG(png []byte) {
	if len(png) == 0 {
		return
	}
	term := os.Getenv("TERM")
	if strings.Contains(term, "kitty") || os.Getenv("KITTY_WINDOW_ID") != "" {
		writeKittyPNG(png)
		return
	}
	if path := lookPath("chafa"); path != "" {
		cmd := exec.Command(path, "--size=40x40")
		cmd.Stdin = bytes.NewReader(png)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err == nil {
			return
		}
	}
	if os.Getenv("TERM_PROGRAM") == "iTerm.app" || os.Getenv("TERM_PROGRAM") == "WezTerm" {
		writeITerm2PNG(png)
		return
	}
	// Many terminals (Ghostty, etc.) accept OSC 1337; try anyway before giving up.
	writeITerm2PNG(png)
	if path := lookPath("chafa"); path == "" {
		fmt.Fprintf(os.Stderr, "(If the image did not appear, install chafa or use Kitty/WezTerm/iTerm2. PNG size: %d bytes.)\n", len(png))
	}
}

func lookPath(name string) string {
	p, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return p
}

func writeITerm2PNG(png []byte) {
	b64 := base64.StdEncoding.EncodeToString(png)
	fmt.Printf("\033]1337;File=inline=1;width=auto;height=auto;base64,%s\a\n", b64)
}

func writeKittyPNG(png []byte) {
	const (
		chunkSize = 4096
		imageID   = 1
	)
	b64 := base64.StdEncoding.EncodeToString(png)
	first := true
	for len(b64) > 0 {
		n := chunkSize
		if n > len(b64) {
			n = len(b64)
		}
		part := b64[:n]
		b64 = b64[n:]
		more := 0
		if len(b64) > 0 {
			more = 1
		}
		// q=1 suppresses terminal OK acknowledgements (see kitty graphics protocol).
		if first {
			fmt.Printf("\033_Gi=%d,f=100,a=T,m=%d,q=1;%s\033\\\n", imageID, more, part)
			first = false
			continue
		}
		fmt.Printf("\033_Gi=%d,m=%d,q=1;%s\033\\\n", imageID, more, part)
	}
}
