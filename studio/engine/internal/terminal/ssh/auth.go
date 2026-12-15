package ssh

import (
	"crypto/x509"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	xssh "golang.org/x/crypto/ssh"

	"studio-engine/internal/terminal/session"
)

// MaxKeyFile is the largest private key file read.
const MaxKeyFile = 64 << 10

var errCancelled = &session.EndError{Reason: session.User, Detail: "sign-in cancelled"}

// methods are the sign-in methods in the order tried (TERM-40). A password session tries the
// password, then keyboard-interactive (many switches ask for the password that way); a key
// session tries its key first, then asks for a password if the device wants one.
func (d *dialing) methods() []xssh.AuthMethod {
	password := xssh.RetryableAuthMethod(xssh.PasswordCallback(d.password), 3)
	interactive := xssh.RetryableAuthMethod(xssh.KeyboardInteractive(d.challenge), 3)
	if d.session.Auth == "key" {
		return []xssh.AuthMethod{xssh.PublicKeysCallback(d.signers), password, interactive}
	}
	return []xssh.AuthMethod{password, interactive}
}

// savedSecret is the remembered password, used once per connection; a second request means
// the device refused it.
func (d *dialing) savedSecret() (string, bool) {
	if d.savedUsed {
		d.savedRefused = d.savedRefused || d.savedFound
		return "", false
	}
	d.savedUsed = true
	if d.session.SecretName == "" {
		return "", false
	}
	secret, found, err := d.options.Secrets.Get(d.session.SecretName)
	if err != nil {
		d.options.Logf("terminal ssh: the remembered password cannot be read: %v", err)
	}
	d.savedFound = found && err == nil
	return secret, d.savedFound
}

func (d *dialing) password() (string, error) {
	if d.session.Auth != "key" {
		if secret, ok := d.savedSecret(); ok {
			return secret, nil
		}
	}
	text := ""
	if d.typed > 0 {
		text = "The device refused that password."
	}
	d.typed++
	answers, err := d.askSecret("Password", text, []session.Prompt{{Text: "Password"}}, d.session.Auth != "key")
	if err != nil {
		return "", err
	}
	return answers[0], nil
}

// challenge answers keyboard-interactive. One hidden question is the password; anything else
// is shown as the device asks it.
func (d *dialing) challenge(name, instruction string, questions []string, echos []bool) ([]string, error) {
	if len(questions) == 0 {
		return nil, nil
	}
	prompts := make([]session.Prompt, len(questions))
	for index, question := range questions {
		prompts[index] = session.Prompt{Text: shown(question), Echo: index < len(echos) && echos[index]}
	}
	single := len(questions) == 1 && !prompts[0].Echo && d.session.Auth != "key"
	if single {
		if secret, ok := d.savedSecret(); ok {
			return []string{secret}, nil
		}
	}
	title, text := shown(name), shown(instruction)
	if title == "" {
		title = "The device asks"
	}
	if single && text == "" && d.typed > 0 {
		text = "The device refused that password."
	}
	if single {
		d.typed++
	}
	return d.askSecret(title, text, prompts, single)
}

// askSecret asks the page; remember is offered only for the session's own password or
// passphrase, and only where Credential Manager is there.
func (d *dialing) askSecret(title, text string, prompts []session.Prompt, remember bool) ([]string, error) {
	if d.savedRefused && text == "" {
		text = "The remembered password was refused."
	}
	canRemember := remember && d.session.SecretName != "" && d.options.Secrets.Available()
	answer, err := d.ask.Ask(d.ctx, session.Question{Kind: session.AskSecret, Title: title, Text: text,
		Prompts: prompts, CanRemember: canRemember})
	if err != nil {
		return nil, err
	}
	if answer.Choice == "cancel" || len(answer.Answers) != len(prompts) {
		return nil, errCancelled
	}
	if canRemember && answer.Remember {
		secret := answer.Answers[0]
		d.remember = &secret
	}
	return answer.Answers, nil
}

// keep runs after a successful sign-in: a password typed with Remember is written to
// Credential Manager; a remembered one the device refused is forgotten.
func (d *dialing) keep() {
	name := d.session.SecretName
	switch {
	case name == "":
	case d.remember != nil:
		if err := d.options.Secrets.Put(name, d.session.User, *d.remember); err != nil {
			d.options.Logf("terminal ssh: the password could not be remembered: %v", err)
		}
	case d.savedRefused:
		_ = d.options.Secrets.Delete(name)
	}
	d.remember = nil
}

// signers reads the session's key file, asking for its passphrase when it has one.
func (d *dialing) signers() ([]xssh.Signer, error) {
	data, err := readKeyFile(d.session.KeyFile)
	if err != nil {
		return nil, &session.EndError{Reason: session.AuthRefused, Detail: "the key file cannot be read"}
	}
	signer, err := xssh.ParsePrivateKey(data)
	var missing *xssh.PassphraseMissingError
	if !errors.As(err, &missing) {
		if err != nil {
			return nil, &session.EndError{Reason: session.AuthRefused, Detail: "not an OpenSSH or PEM private key; convert .ppk files with PuTTYgen"}
		}
		return []xssh.Signer{signer}, nil
	}
	title := "Passphrase for " + filepath.Base(d.session.KeyFile)
	text := ""
	for range 3 {
		passphrase, ok := d.savedSecret()
		if !ok {
			answers, err := d.askSecret(title, text, []session.Prompt{{Text: "Passphrase"}}, true)
			if err != nil {
				return nil, err
			}
			passphrase = answers[0]
		}
		signer, err = xssh.ParsePrivateKeyWithPassphrase(data, []byte(passphrase))
		if err == nil {
			return []xssh.Signer{signer}, nil
		}
		if !errors.Is(err, x509.IncorrectPasswordError) {
			return nil, &session.EndError{Reason: session.AuthRefused, Detail: "the key file cannot be opened"}
		}
		d.remember, text = nil, "Wrong passphrase."
	}
	return nil, &session.EndError{Reason: session.AuthRefused, Detail: "wrong passphrase for the key file"}
}

func readKeyFile(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxKeyFile+1))
	if err == nil && len(data) > MaxKeyFile {
		err = errors.New("too large for a key file")
	}
	return data, err
}

// shown is device text for the page: no control characters, at most 300 characters.
func shown(text string) string {
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1
		}
		return r
	}, strings.TrimSpace(text))
	if runes := []rune(text); len(runes) > 300 {
		text = string(runes[:300])
	}
	return text
}
