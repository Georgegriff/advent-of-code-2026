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

func TestPressButtonNumber(t *testing.T) {

	button := CreateButton("[9]")
	checkString(t, button.Press("0"), "9")
	checkString(t, button.Press("1"), "19")
	checkString(t, button.Press("99"), "999")

}

func TestPressButtonDivNumber(t *testing.T) {

	button := CreateButton("[/7]")
	checkString(t, button.Press("118"), "16")
	checkString(t, button.Press("16"), "2")

}

func TestPressButtonReplace(t *testing.T) {

	button := CreateButton("[1->8]")
	checkString(t, button.Press("101"), "808")

	button2 := CreateButton("[0->8]")
	checkString(t, button2.Press("0"), "8")

}

func TestPressButtonBackspace(t *testing.T) {

	button := CreateButton("[bksp]")
	checkString(t, button.Press("1"), "0")

	button2 := CreateButton("[bksp]")
	checkString(t, button2.Press("26"), "2")

}

func TestPressButtonOct(t *testing.T) {
	button := CreateButton("[oct]")
	checkString(t, button.Press("123"), "173")
	checkString(t, button.Press("173"), "255")

}

func TestButtonPrint(t *testing.T) {

	checkString(t, CreateButton("[9]").String(), "[9]")
	checkString(t, CreateButton("[*9]").String(), "[*9]")
	checkString(t, CreateButton("[/9]").String(), "[/9]")
	checkString(t, CreateButton("[1->9]").String(), "[1->9]")
	checkString(t, CreateButton("[oct]").String(), "[oct]")
	checkString(t, CreateButton("[bksp]").String(), "[bksp]")

}

func TestParseEmptyProgram(t *testing.T) {
	buttons := CreateButtons("")
	checkInt(t, len(buttons), 0)

}
func TestParseButtonProgram(t *testing.T) {
	buttons := CreateButtons("[9][oct][bksp]")
	checkInt(t, len(buttons), 3)
	checkString(t, buttons[0].String(), "[9]")
	checkString(t, buttons[1].String(), "[oct]")
	checkString(t, buttons[2].String(), "[bksp]")
}

func TestParseButtonProgramWithSpaces(t *testing.T) {
	buttons := CreateButtons("[9] [*9] [/2] [1->9] [oct] [bksp]")
	checkInt(t, len(buttons), 6)
	checkString(t, buttons[0].String(), "[9]")
	checkString(t, buttons[1].String(), "[*9]")
	checkString(t, buttons[2].String(), "[/2]")
	checkString(t, buttons[3].String(), "[1->9]")
	checkString(t, buttons[4].String(), "[oct]")
	checkString(t, buttons[5].String(), "[bksp]")
}
