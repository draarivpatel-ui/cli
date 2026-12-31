package cli

import (
	"context"
	"flag"
	"io"
	"math/rand"
	"reflect"
	"testing"
)

type urfaveWalkPlainValues struct {
	str  string
	num  int
	bool bool
	args []string
}

func urfaveWalkReference(args []string) (urfaveWalkPlainValues, error) {
	var values urfaveWalkPlainValues
	fs := flag.NewFlagSet("app", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&values.str, "str", "default", "")
	fs.StringVar(&values.str, "s", "default", "")
	fs.IntVar(&values.num, "num", 7, "")
	fs.IntVar(&values.num, "n", 7, "")
	fs.BoolVar(&values.bool, "bool", false, "")
	fs.BoolVar(&values.bool, "b", false, "")
	err := fs.Parse(args)
	values.args = fs.Args()
	return values, err
}

func urfaveWalkCLI(args []string) (urfaveWalkPlainValues, error) {
	one := 1
	cmd := &Command{
		Name:           "app",
		HideHelp:       true,
		HideHelpCommand: true,
		HideVersion:    true,
		StopOnNthArg:   &one,
		Writer:         io.Discard,
		ErrWriter:      io.Discard,
		ExitErrHandler: func(context.Context, *Command, error) {},
		Flags: []Flag{
			&StringFlag{Name: "str", Aliases: []string{"s"}, Value: "default"},
			&IntFlag{Name: "num", Aliases: []string{"n"}, Value: 7},
			&BoolFlag{Name: "bool", Aliases: []string{"b"}},
		},
		Action: func(context.Context, *Command) error { return nil },
	}
	err := cmd.Run(context.Background(), append([]string{"app"}, args...))
	return urfaveWalkPlainValues{
		str:  cmd.String("str"),
		num:  cmd.Int("num"),
		bool: cmd.Bool("bool"),
		args: cmd.Args().Slice(),
	}, err
}

func TestUrfaveWalkProbePlainFlagDifferential(t *testing.T) {
	tokens := []string{
		"--str", "-str", "-s", "--str=x", "-s=y",
		"--num", "-n", "--num=0x10", "-n=4", "-n5",
		"--bool", "-b", "--bool=false",
		"arg", "3", "--", "--missing", "-",
	}
	check := func(args []string) {
		t.Helper()
		want, wantErr := urfaveWalkReference(args)
		got, gotErr := urfaveWalkCLI(args)
		if (wantErr == nil) != (gotErr == nil) {
			t.Fatalf("args %q: reference error %v, cli error %v", args, wantErr, gotErr)
		}
		if wantErr == nil && !reflect.DeepEqual(want, got) {
			t.Fatalf("args %q: reference %+v, cli %+v", args, want, got)
		}
	}

	var visit func([]string, int)
	visit = func(prefix []string, remaining int) {
		if len(prefix) > 0 {
			check(prefix)
		}
		if remaining == 0 {
			return
		}
		for _, token := range tokens {
			visit(append(prefix, token), remaining-1)
		}
	}
	visit(nil, 3)

	random := rand.New(rand.NewSource(31))
	for range 3000 {
		args := make([]string, 4+random.Intn(3))
		for i := range args {
			args[i] = tokens[random.Intn(len(tokens))]
		}
		check(args)
	}
}

func urfaveWalkRun(cmd *Command, args ...string) error {
	if cmd.Writer == nil {
		cmd.Writer = io.Discard
	}
	if cmd.ErrWriter == nil {
		cmd.ErrWriter = io.Discard
	}
	if cmd.ExitErrHandler == nil {
		cmd.ExitErrHandler = func(context.Context, *Command, error) {}
	}
	return cmd.Run(context.Background(), append([]string{"app"}, args...))
}

func TestUrfaveWalkProbeDocumentedEdges(t *testing.T) {
	t.Run("negative number is positional", func(t *testing.T) {
		cmd := &Command{HideHelp: true, Action: func(context.Context, *Command) error { return nil }}
		if err := urfaveWalkRun(cmd, "-5"); err != nil {
			t.Fatal(err)
		}
		if got := cmd.Args().Slice(); !reflect.DeepEqual(got, []string{"-5"}) {
			t.Fatalf("args %q", got)
		}
	})

	t.Run("double dash", func(t *testing.T) {
		cmd := &Command{HideHelp: true, Flags: []Flag{&StringFlag{Name: "str"}}, Action: func(context.Context, *Command) error { return nil }}
		if err := urfaveWalkRun(cmd, "--", "--str", "x"); err != nil {
			t.Fatal(err)
		}
		if cmd.String("str") != "" || !reflect.DeepEqual(cmd.Args().Slice(), []string{"--str", "x"}) {
			t.Fatalf("str %q args %q", cmd.String("str"), cmd.Args().Slice())
		}
	})

	t.Run("stop on first argument", func(t *testing.T) {
		one := 1
		cmd := &Command{HideHelp: true, StopOnNthArg: &one, Flags: []Flag{&StringFlag{Name: "str"}}, Action: func(context.Context, *Command) error { return nil }}
		if err := urfaveWalkRun(cmd, "one", "--str", "x"); err != nil {
			t.Fatal(err)
		}
		if cmd.String("str") != "" || !reflect.DeepEqual(cmd.Args().Slice(), []string{"one", "--str", "x"}) {
			t.Fatalf("str %q args %q", cmd.String("str"), cmd.Args().Slice())
		}
	})

	t.Run("short group and equals value", func(t *testing.T) {
		cmd := &Command{
			HideHelp: true, UseShortOptionHandling: true,
			Flags: []Flag{&BoolFlag{Name: "a"}, &BoolFlag{Name: "b"}, &IntFlag{Name: "n"}},
			Action: func(context.Context, *Command) error { return nil },
		}
		if err := urfaveWalkRun(cmd, "-ab", "-n=5"); err != nil {
			t.Fatal(err)
		}
		if !cmd.Bool("a") || !cmd.Bool("b") || cmd.Int("n") != 5 {
			t.Fatalf("a %v b %v n %d", cmd.Bool("a"), cmd.Bool("b"), cmd.Int("n"))
		}
	})

	t.Run("attached short value is recorded", func(t *testing.T) {
		cmd := &Command{
			HideHelp: true, UseShortOptionHandling: true,
			Flags: []Flag{&IntFlag{Name: "n"}}, Action: func(context.Context, *Command) error { return nil },
		}
		err := urfaveWalkRun(cmd, "-n5")
		t.Logf("-n5: value %d, error %v", cmd.Int("n"), err)
	})

	t.Run("slice separator", func(t *testing.T) {
		cmd := &Command{HideHelp: true, SliceFlagSeparator: ";", Flags: []Flag{&StringSliceFlag{Name: "item"}}, Action: func(context.Context, *Command) error { return nil }}
		if err := urfaveWalkRun(cmd, "--item", "a;b", "--item", "c"); err != nil {
			t.Fatal(err)
		}
		if got := cmd.StringSlice("item"); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
			t.Fatalf("slice %q", got)
		}
	})

	t.Run("disabled slice separator", func(t *testing.T) {
		cmd := &Command{HideHelp: true, DisableSliceFlagSeparator: true, Flags: []Flag{&StringSliceFlag{Name: "item"}}, Action: func(context.Context, *Command) error { return nil }}
		if err := urfaveWalkRun(cmd, "--item", "a,b"); err != nil {
			t.Fatal(err)
		}
		if got := cmd.StringSlice("item"); !reflect.DeepEqual(got, []string{"a,b"}) {
			t.Fatalf("slice %q", got)
		}
	})

	t.Run("map separator", func(t *testing.T) {
		cmd := &Command{HideHelp: true, MapFlagKeyValueSeparator: ":", Flags: []Flag{&StringMapFlag{Name: "map"}}, Action: func(context.Context, *Command) error { return nil }}
		if err := urfaveWalkRun(cmd, "--map", "a:1,b:2"); err != nil {
			t.Fatal(err)
		}
		want := map[string]string{"a": "1", "b": "2"}
		if got := cmd.StringMap("map"); !reflect.DeepEqual(got, want) {
			t.Fatalf("map %v", got)
		}
	})

	t.Run("inverse bool", func(t *testing.T) {
		cmd := &Command{HideHelp: true, Flags: []Flag{&BoolWithInverseFlag{Name: "env", Value: true}}, Action: func(context.Context, *Command) error { return nil }}
		if err := urfaveWalkRun(cmd, "--no-env"); err != nil {
			t.Fatal(err)
		}
		if cmd.Bool("env") || !cmd.IsSet("env") || cmd.Count("env") != 1 {
			t.Fatalf("value %v set %v count %d", cmd.Bool("env"), cmd.IsSet("env"), cmd.Count("env"))
		}
	})

	t.Run("argument min and max", func(t *testing.T) {
		cmd := &Command{HideHelp: true, Arguments: []Argument{&StringArgs{Name: "list", Min: 2, Max: 3}}, Action: func(context.Context, *Command) error { return nil }}
		if err := urfaveWalkRun(cmd, "a", "b", "c", "d"); err != nil {
			t.Fatal(err)
		}
		if got := cmd.StringArgs("list"); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
			t.Fatalf("values %q", got)
		}
		if got := cmd.Args().Slice(); !reflect.DeepEqual(got, []string{"d"}) {
			t.Fatalf("leftover %q", got)
		}
	})

	t.Run("required argument", func(t *testing.T) {
		cmd := &Command{HideHelp: true, Arguments: []Argument{&StringArg{Name: "name", Required: true}}, Action: func(context.Context, *Command) error { return nil }}
		err := urfaveWalkRun(cmd)
		if err == nil || err.Error() != `Required argument "name" not set` {
			t.Fatalf("error %v", err)
		}
	})

	t.Run("mutually exclusive flags", func(t *testing.T) {
		cmd := &Command{
			HideHelp: true,
			MutuallyExclusiveFlags: []MutuallyExclusiveFlags{{Flags: [][]Flag{{&BoolFlag{Name: "a"}}, {&BoolFlag{Name: "b"}}}}},
			Action: func(context.Context, *Command) error { return nil },
		}
		if err := urfaveWalkRun(cmd, "--a", "--b"); err == nil {
			t.Fatal("expected an error")
		}
	})

	t.Run("empty string source satisfies required", func(t *testing.T) {
		t.Setenv("URFAVE_WALK_EMPTY", "")
		cmd := &Command{HideHelp: true, Flags: []Flag{&StringFlag{Name: "name", Required: true, Sources: EnvVars("URFAVE_WALK_EMPTY")}}, Action: func(context.Context, *Command) error { return nil }}
		if err := urfaveWalkRun(cmd); err != nil {
			t.Fatal(err)
		}
		if !cmd.IsSet("name") || cmd.String("name") != "" {
			t.Fatalf("set %v value %q", cmd.IsSet("name"), cmd.String("name"))
		}
	})

	t.Run("empty int source does not satisfy required", func(t *testing.T) {
		t.Setenv("URFAVE_WALK_EMPTY", "")
		cmd := &Command{HideHelp: true, Flags: []Flag{&IntFlag{Name: "num", Required: true, Sources: EnvVars("URFAVE_WALK_EMPTY")}}, Action: func(context.Context, *Command) error { return nil }}
		if err := urfaveWalkRun(cmd); err == nil {
			t.Fatal("expected an error")
		}
	})

	t.Run("destination resets to default", func(t *testing.T) {
		var destination string
		cmd := &Command{HideHelp: true, Flags: []Flag{&StringFlag{Name: "str", Value: "default", Destination: &destination}}, Action: func(context.Context, *Command) error { return nil }}
		for _, test := range []struct {
			args []string
			want string
		}{{nil, "default"}, {[]string{"--str", "given"}, "given"}, {nil, "default"}} {
			if err := urfaveWalkRun(cmd, test.args...); err != nil {
				t.Fatal(err)
			}
			if destination != test.want {
				t.Fatalf("args %q: destination %q, want %q", test.args, destination, test.want)
			}
		}
	})
}
