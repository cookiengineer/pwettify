package sql

import "strings"
import "testing"

func TestFormatSelect(t *testing.T) {

	input := []byte("select a,b from t where x=1 and y=2;")
	expected := "SELECT a, b\nFROM t\nWHERE x = 1\n\tAND y = 2;\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatSubquery(t *testing.T) {

	input := []byte("select * from (select id,name from users where id=1) as u join orders o on o.uid=u.id where u.name like 'a%';")
	expected := "SELECT *\nFROM (\n\tSELECT id, name\n\tFROM users\n\tWHERE id = 1\n) AS u\nJOIN orders o\nON o.uid = u.id\nWHERE u.name LIKE 'a%';\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatInsertDelete(t *testing.T) {

	input := []byte("insert into t(a,b) values(1,'x'); delete from t where a=1;")
	expected := "INSERT INTO t(a, b)\nVALUES (1, 'x');\n\nDELETE FROM t\nWHERE a = 1;\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatPreservesComments(t *testing.T) {

	input := []byte("select a -- hello\nfrom t /* block */ where a=1;")
	expected := "SELECT a -- hello\nFROM t /* block */\nWHERE a = 1;\n"

	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(output) != expected {
		t.Fatalf("unexpected output:\n%s\nexpected:\n%s", output, expected)
	}

}

func TestFormatPreservesStrings(t *testing.T) {

	input := []byte("select $tag$hello  world$tag$;")
	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if strings.Contains(string(output), "$tag$hello  world$tag$") == false {
		t.Fatalf("dollar quoted string was changed:\n%s", output)
	}

}

func TestFormatPreservesPostgresOperators(t *testing.T) {

	input := []byte("select data->>'a',data#>>'{b}',a::int from t;")
	output, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	result := string(output)

	if strings.Contains(result, "data->>'a'") == false {
		t.Fatalf("->> operator was changed:\n%s", result)
	}

	if strings.Contains(result, "data#>>'{b}'") == false {
		t.Fatalf("#>> operator was changed:\n%s", result)
	}

	if strings.Contains(result, "a::INT") == false {
		t.Fatalf(":: operator was changed:\n%s", result)
	}

}

func TestFormatIdempotent(t *testing.T) {

	input := []byte("select a,b from t where x=1 and y=2;")

	first, err := Format(input)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	second, err := Format(first)

	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	if string(first) != string(second) {
		t.Fatalf("formatting is not idempotent:\n%s\n%s", first, second)
	}

}

func TestSupports(t *testing.T) {

	tests := []struct {
		name   string
		input  string
		result bool
	}{
		{"select", "select 1;", true},
		{"insert", "insert into t values (1);", true},
		{"ini", "[server]\nhost=localhost\n", false},
		{"json", `{"a":1}`, false},
		{"php", "<?php echo 1;", false},
		{"empty", "", false},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {
			if result := Supports([]byte(test.input)); result != test.result {
				t.Fatalf("Supports returned %t, expected %t", result, test.result)
			}
		})

	}

}
