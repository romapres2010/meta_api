package apiservice

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"path/filepath"

	"github.com/stretchr/testify/suite"
	"gopkg.in/src-d/proteus.v1/protobuf"
)

func TestGenerator(t *testing.T) {
	suite.Run(t, new(GenSuite))
}

type GenSuite struct {
	suite.Suite
	path string
	g    *protobuf.Generator
	buf  *bytes.Buffer
}

func (s *GenSuite) SetupTest() {
	var err error
	//s.path, err = ioutil.TempDir("", "proteus")
	s.path, err = os.MkdirTemp("", "proteus")
	s.Nil(err)

	s.buf = bytes.NewBuffer(nil)
	s.g = protobuf.NewGenerator(s.path)
}

func (s *GenSuite) TearDownTest() {
	s.Nil(os.RemoveAll(s.path))
}

const expectedOptionsIndented = `	option bar = true;
	option foo = "bar";
`

const expectedOptions = `option bar = true;
option foo = "bar";
`

//func (s *GenSuite) TestWriteOptions() {
//	options := protobuf.Options{
//		"foo": protobuf.NewStringValue("bar"),
//		"bar": protobuf.NewLiteralValue("true"),
//	}
//
//	writeOptions(s.buf, options, true)
//	s.Equal(expectedOptionsIndented, s.buf.String())
//
//	s.buf.Reset()
//	writeOptions(s.buf, options, false)
//	s.Equal(expectedOptions, s.buf.String())
//}

const expectedEnum = `// Possible pony races
enum PonyRace {
	option is_cute = true;
	// Pink cutie
	PINK_CUTIE = 0;
	RED_FURY = 1 [bar = "baz", foo = true];
}
`

var mockEnum = &protobuf.Enum{
	Docs: []string{"Possible pony races"},
	Name: "PonyRace",
	Options: protobuf.Options{
		"is_cute": protobuf.NewLiteralValue("true"),
	},
	Values: []*protobuf.EnumValue{
		{
			Docs:  []string{"Pink cutie"},
			Name:  "PINK_CUTIE",
			Value: 0,
		},
		{
			Name:  "RED_FURY",
			Value: 1,
			Options: protobuf.Options{
				"foo": protobuf.NewLiteralValue("true"),
				"bar": protobuf.NewStringValue("baz"),
			},
		},
	},
}

//func (s *GenSuite) TestWriteEnum() {
//	writeEnum(s.buf, mockEnum)
//	s.Equal(expectedEnum, s.buf.String())
//}

const expectedMsg = `// Pony is so fancy
// and so fluffy
message Pony {
	option is_cute = true;
	reserved 5, 6;
	// Name of the pony
	string name = 1 [bar = "baz", foo = true];
	// Time the pony was born
	google.protobuf.Timestamp born_at = 2;
	// Pony's race
	foo.bar.PonyRace race = 3;
	// All the fancy nicknames the pony has
	repeated string nick_names = 4;
}
`

var mockMsg = &protobuf.Message{
	Docs: []string{
		"Pony is so fancy",
		"and so fluffy",
	},
	Name: "Pony",
	Options: protobuf.Options{
		"is_cute": protobuf.NewLiteralValue("true"),
	},
	Reserved: []uint{5, 6},
	Fields: []*protobuf.Field{
		{
			Docs: []string{
				"Name of the pony",
			},
			Name: "name",
			Type: protobuf.NewBasic("string"),
			Pos:  1,
			Options: protobuf.Options{
				"foo": protobuf.NewLiteralValue("true"),
				"bar": protobuf.NewStringValue("baz"),
			},
		},
		{
			Docs: []string{"Time the pony was born"},
			Name: "born_at",
			Type: protobuf.NewNamed("google.protobuf", "Timestamp"),
			Pos:  2,
		},
		{
			Docs: []string{"Pony's race"},
			Name: "race",
			Type: protobuf.NewNamed("foo.bar", "PonyRace"),
			Pos:  3,
		},
		{
			Docs:     []string{"All the fancy nicknames the pony has"},
			Name:     "nick_names",
			Repeated: true,
			Type:     protobuf.NewBasic("string"),
			Pos:      4,
		},
	},
}

//func (s *GenSuite) TestWriteMessage() {
//	writeMessage(s.buf, mockMsg)
//	s.Equal(expectedMsg, s.buf.String())
//}

var mockRpcs = []*protobuf.RPC{
	{
		Docs:   []string{"DoFoo does a lot of Foo"},
		Name:   "DoFoo",
		Input:  protobuf.NewNamed("foo.bar", "DoFooRequest"),
		Output: protobuf.NewNamed("foo.bar", "DoFooResponse"),
	},
	{
		Docs:   []string{"DoBar does a lot of Bar"},
		Name:   "DoBar",
		Input:  protobuf.NewNamed("foo.bar", "DoBarRequest"),
		Output: protobuf.NewNamed("foo.bar", "DoBarResponse"),
	},
}

const expectedService = `service BarService {
	// DoFoo does a lot of Foo
	rpc DoFoo (foo.bar.DoFooRequest) returns (foo.bar.DoFooResponse);
	// DoBar does a lot of Bar
	rpc DoBar (foo.bar.DoBarRequest) returns (foo.bar.DoBarResponse);
}

`

//func (s *GenSuite) TestWriteService() {
//	writeService(s.buf, &Package{
//		Name: "foo.bar",
//		RPCs: mockRpcs,
//	})
//	s.Equal(expectedService, s.buf.String())
//}

var expectedProto = fmt.Sprintf(`syntax = "proto3";
package foo.bar;

import "google/protobuf/timestamp.proto";

option foo = true;

%s
%s
%s`, expectedMsg, expectedEnum, expectedService)

func (s *GenSuite) TestGenerate() {
	err := s.g.Generate(&protobuf.Package{
		Name:     "foo.bar",
		Imports:  []string{"google/protobuf/timestamp.proto"},
		Messages: []*protobuf.Message{mockMsg},
		Enums:    []*protobuf.Enum{mockEnum},
		Options:  protobuf.Options{"foo": protobuf.NewLiteralValue("true")},
		RPCs:     mockRpcs,
	})
	s.Nil(err)

	b, err := os.ReadFile(filepath.Join(s.path, "generated.proto"))
	s.Nil(err)

	s.Equal(expectedProto, string(b))
}
