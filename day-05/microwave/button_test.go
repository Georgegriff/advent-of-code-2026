package microwave

import "testing"

func checkString(t *testing.T, got, want string) {
	if got != want {
		t.Errorf("got %s, wanted %s", got, want)
	}
}

func checkInt(t *testing.T, got, want int) {
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestParseNumber(t *testing.T) {

	button := CreateButton("[3]")
	checkInt(t, int(button.Type), int(NUM))
	checkInt(t, len(button.Values), 1)
	checkInt(t, button.Values[0], 3)
}

func TestParseNumberMultiDigit(t *testing.T) {

	button := CreateButton("[123]")
	checkInt(t, int(button.Type), int(NUM))
	checkInt(t, len(button.Values), 1)
	checkInt(t, button.Values[0], 123)
}

func TestParseMult(t *testing.T) {

	button := CreateButton("[*9]")
	checkInt(t, int(button.Type), int(MULT))
	checkInt(t, len(button.Values), 1)
	checkInt(t, button.Values[0], 9)
}

func TestParseDiv(t *testing.T) {

	button := CreateButton("[/9]")
	checkInt(t, int(button.Type), int(DIV))
	checkInt(t, len(button.Values), 1)
	checkInt(t, button.Values[0], 9)
}

func TestParseReplace(t *testing.T) {

	button := CreateButton("[1->9]")
	checkInt(t, int(button.Type), int(REPLACE))
	checkInt(t, len(button.Values), 2)
	checkInt(t, button.Values[0], 1)
	checkInt(t, button.Values[1], 9)

}

func TestParseOct(t *testing.T) {

	button := CreateButton("[oct]")
	checkInt(t, int(button.Type), int(OCT))
	if button.Values != nil {
		t.Errorf("expected nil but not nil: %T", button.Values)
	}
}

func TestParseBksp(t *testing.T) {

	button := CreateButton("[bksp]")
	checkInt(t, int(button.Type), int(BKSP))
	if button.Values != nil {
		t.Errorf("expected nil but not nil: %T", button.Values)
	}
}

// func TestButtonPrint(t *testing.T) {

// 	checkString(t, CreateButton("[9]").String(), "[9]")
// 	checkString(t, CreateButton("[*9]").String(), "[*9]")
// 	checkString(t, CreateButton("[/9]").String(), "[/9]")
// 	checkString(t, CreateButton("[1-9]").String(), "[1->9]")
// 	checkString(t, CreateButton("[oct]").String(), "[oct]")
// 	checkString(t, CreateButton("[bksp]").String(), "[bksp]")

// }
