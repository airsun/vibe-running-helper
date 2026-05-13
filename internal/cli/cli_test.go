package cli

import (
	"flag"
	"reflect"
	"testing"
)

func TestSplitFlagArgsAllowsTrailingBoolFlags(t *testing.T) {
	fs := flag.NewFlagSet("stop", flag.ContinueOnError)
	fs.Bool("yes", false, "")
	fs.Bool("force", false, "")

	flags, positional := splitFlagArgs(fs, []string{":48991", "--yes", "--force"})
	if !reflect.DeepEqual(flags, []string{"--yes", "--force"}) {
		t.Fatalf("flags = %#v", flags)
	}
	if !reflect.DeepEqual(positional, []string{":48991"}) {
		t.Fatalf("positional = %#v", positional)
	}
}

func TestSplitFlagArgsKeepsFlagValuesWithFlags(t *testing.T) {
	fs := flag.NewFlagSet("detail", flag.ContinueOnError)
	fs.String("root", "", "")
	fs.Bool("json", false, "")

	flags, positional := splitFlagArgs(fs, []string{"1", "--root", "/tmp/work", "--json"})
	if !reflect.DeepEqual(flags, []string{"--root", "/tmp/work", "--json"}) {
		t.Fatalf("flags = %#v", flags)
	}
	if !reflect.DeepEqual(positional, []string{"1"}) {
		t.Fatalf("positional = %#v", positional)
	}
}

func TestParseInterspersed(t *testing.T) {
	fs := flag.NewFlagSet("plan-stop", flag.ContinueOnError)
	force := fs.Bool("force", false, "")
	root := fs.String("root", "", "")

	if err := parseInterspersed(fs, []string{":48991", "--force", "--root", "/tmp/work"}); err != nil {
		t.Fatal(err)
	}
	if !*force {
		t.Fatal("expected force flag")
	}
	if *root != "/tmp/work" {
		t.Fatalf("root = %q", *root)
	}
	if fs.NArg() != 1 || fs.Arg(0) != ":48991" {
		t.Fatalf("args = %#v", fs.Args())
	}
}
