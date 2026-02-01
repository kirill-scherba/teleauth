package teleauth

import "testing"

func TestTeleauth(t *testing.T) {

	t.Run("GenerateCode", func(t *testing.T) {

		tel := Teleauth{}
		code := tel.generateCode(4)
		t.Log("GenerateCode:", code)

	})
}
