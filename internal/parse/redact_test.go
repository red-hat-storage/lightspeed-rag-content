package parse

import "strings"
import "testing"

func TestRedactSecretsReplacesSampleCredentials(t *testing.T) {
	input := "" +
		"email   : admin@example.com\n" +
		"password : Abcdefghij123456==\n" +
		"AWS_ACCESS_KEY_ID     : Abcd1234Efgh5678Ijkl\n" +
		"AWS_SECRET_ACCESS_KEY : Abcd1234/Efgh5678+Ijkl9012\n" +
		"AWS_SECRET_ACCESS_KEY:\n" +
		" Wi9kcFluSWxHRzlW1234==\n" +
		"AWS_SECRET_ACCESS_KEY=<AWS_SECRET_ACCESS_KEY>\n" +
		"AWS_SECRET_ACCESS_KEY=$NOOBAA_SECRET_KEY aws --endpoint\n" +
		"AWS_ACCESS_KEY_ID: ***\n"

	got := RedactSecrets(input)

	for _, secret := range []string{
		"Abcdefghij123456==",
		"Abcd1234Efgh5678Ijkl",
		"Abcd1234/Efgh5678+Ijkl9012",
		"Wi9kcFluSWxHRzlW1234==",
	} {
		if strings.Contains(got, secret) {
			t.Errorf("redacted text still contains %q\n%s", secret, got)
		}
	}
	if !strings.Contains(got, "password : <redacted>") {
		t.Errorf("password line was not redacted:\n%s", got)
	}
	if !strings.Contains(got, "AWS_SECRET_ACCESS_KEY=<AWS_SECRET_ACCESS_KEY>") {
		t.Errorf("placeholder was changed:\n%s", got)
	}
	if !strings.Contains(got, "AWS_SECRET_ACCESS_KEY=$NOOBAA_SECRET_KEY aws --endpoint") {
		t.Errorf("shell variable was changed:\n%s", got)
	}
	if !strings.Contains(got, "admin@example.com") {
		t.Errorf("unrelated text was changed:\n%s", got)
	}
}
