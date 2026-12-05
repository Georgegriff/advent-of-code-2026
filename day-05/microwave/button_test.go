package microwave

import (
	"testing"

	"aoc/utils"
)

func TestParseNumber(t *testing.T) {

	button := CreateButton("[3]")
	utils.CheckInt(t, int(button.Type), int(NUM))
	utils.CheckInt(t, len(button.Values), 1)
	utils.CheckInt(t, button.Values[0], 3)
}

func TestParseNumberMultiDigit(t *testing.T) {

	button := CreateButton("[123]")
	utils.CheckInt(t, int(button.Type), int(NUM))
	utils.CheckInt(t, len(button.Values), 1)
	utils.CheckInt(t, button.Values[0], 123)
}

func TestParseMult(t *testing.T) {

	button := CreateButton("[*9]")
	utils.CheckInt(t, int(button.Type), int(MULT))
	utils.CheckInt(t, len(button.Values), 1)
	utils.CheckInt(t, button.Values[0], 9)
}

func TestParseDiv(t *testing.T) {

	button := CreateButton("[/9]")
	utils.CheckInt(t, int(button.Type), int(DIV))
	utils.CheckInt(t, len(button.Values), 1)
	utils.CheckInt(t, button.Values[0], 9)
}

func TestParseReplace(t *testing.T) {

	button := CreateButton("[1->9]")
	utils.CheckInt(t, int(button.Type), int(REPLACE))
	utils.CheckInt(t, len(button.Values), 2)
	utils.CheckInt(t, button.Values[0], 1)
	utils.CheckInt(t, button.Values[1], 9)

}

func TestParseOct(t *testing.T) {

	button := CreateButton("[oct]")
	utils.CheckInt(t, int(button.Type), int(OCT))
	if button.Values != nil {
		t.Errorf("expected nil but not nil: %T", button.Values)
	}
}

func TestParseBksp(t *testing.T) {

	button := CreateButton("[bksp]")
	utils.CheckInt(t, int(button.Type), int(BKSP))
	if button.Values != nil {
		t.Errorf("expected nil but not nil: %T", button.Values)
	}
}

func TestPressButtonNumber(t *testing.T) {

	button := CreateButton("[9]")
	utils.CheckString(t, button.Press("0"), "9")
	utils.CheckString(t, button.Press("1"), "19")
	utils.CheckString(t, button.Press("99"), "999")

}

func TestButtonPressOver4Digit(t *testing.T) {

	button := CreateButton("[9]")
	utils.CheckString(t, button.PressWithMax("8192"), "8192")
}

func TestPressButtonDivNumber(t *testing.T) {

	button := CreateButton("[/7]")
	utils.CheckString(t, button.Press("118"), "16")
	utils.CheckString(t, button.Press("16"), "2")

}

func TestPressButtonReplace(t *testing.T) {

	button := CreateButton("[1->8]")
	utils.CheckString(t, button.Press("101"), "808")

	button2 := CreateButton("[0->8]")
	utils.CheckString(t, button2.Press("0"), "8")

}

func TestPressButtonBackspace(t *testing.T) {

	button := CreateButton("[bksp]")
	utils.CheckString(t, button.Press("1"), "0")

	button2 := CreateButton("[bksp]")
	utils.CheckString(t, button2.Press("26"), "2")

}

func TestPressButtonOct(t *testing.T) {
	button := CreateButton("[oct]")
	utils.CheckString(t, button.Press("123"), "173")
	utils.CheckString(t, button.Press("173"), "255")

	utils.CheckString(t, button.Press("0"), "0")

}

func TestButtonPrint(t *testing.T) {

	utils.CheckString(t, CreateButton("[9]").String(), "[9]")
	utils.CheckString(t, CreateButton("[*9]").String(), "[*9]")
	utils.CheckString(t, CreateButton("[/9]").String(), "[/9]")
	utils.CheckString(t, CreateButton("[1->9]").String(), "[1->9]")
	utils.CheckString(t, CreateButton("[oct]").String(), "[oct]")
	utils.CheckString(t, CreateButton("[bksp]").String(), "[bksp]")

}

func TestParseEmptyProgram(t *testing.T) {
	buttons := CreateButtons("")
	utils.CheckInt(t, len(buttons), 0)

}
func TestParseButtonProgram(t *testing.T) {
	buttons := CreateButtons("[9][oct][bksp]")
	utils.CheckInt(t, len(buttons), 3)
	utils.CheckString(t, buttons[0].String(), "[9]")
	utils.CheckString(t, buttons[1].String(), "[oct]")
	utils.CheckString(t, buttons[2].String(), "[bksp]")
}

func TestParseButtonProgramWithSpaces(t *testing.T) {
	buttons := CreateButtons("[9] [*9] [/2] [1->9] [oct] [bksp]")
	utils.CheckInt(t, len(buttons), 6)
	utils.CheckString(t, buttons[0].String(), "[9]")
	utils.CheckString(t, buttons[1].String(), "[*9]")
	utils.CheckString(t, buttons[2].String(), "[/2]")
	utils.CheckString(t, buttons[3].String(), "[1->9]")
	utils.CheckString(t, buttons[4].String(), "[oct]")
	utils.CheckString(t, buttons[5].String(), "[bksp]")
}
