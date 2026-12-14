package auth

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/mintthiha/party-games/server/internal/game"
)

const (
	// maxEmailBytes is the longest address that mail servers accept.
	maxEmailBytes = 254

	// minPasswordChars is the only strength rule. Length helps far more than
	// demanding a digit and a symbol, which mostly produces "Password1!".
	minPasswordChars = 8

	// maxPasswordBytes is bcrypt's own limit: it cannot take more than 72 bytes.
	// Bytes, not characters, so an accented letter counts for two.
	maxPasswordBytes = 72

	// maxNameChars matches the longest name a room allows (room.maxNameLen), so
	// a saved name is never cut short when its owner joins a room.
	maxNameChars = 24

	// maxAvatarBytes is longer than any avatar's name.
	maxAvatarBytes = 24
)

// normalizeEmail returns the one form of an address that is stored and looked
// up, so "Sam@Example.com " and "sam@example.com" are the same account. It
// returns ErrInvalidEmail if the input is not a bare address.
func normalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if len(email) > maxEmailBytes {
		return "", ErrInvalidEmail
	}
	// ParseAddress also accepts "Sam <sam@example.com>". Comparing its answer
	// with the input rejects that form.
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", ErrInvalidEmail
	}
	return email, nil
}

// checkPassword reports whether a new password is acceptable.
func checkPassword(pw string) error {
	if utf8.RuneCountInString(pw) < minPasswordChars {
		return ErrPasswordTooShort
	}
	if len(pw) > maxPasswordBytes {
		return ErrPasswordTooLong
	}
	return nil
}

// checkAvatar reports whether an avatar could be a name the client uses: a few
// lowercase letters. Which characters exist is the client's business, since it
// draws them, so adding one needs no change here.
func checkAvatar(avatar string) error {
	if avatar == "" || len(avatar) > maxAvatarBytes {
		return ErrInvalidAvatar
	}
	for _, r := range avatar {
		if r < 'a' || r > 'z' {
			return ErrInvalidAvatar
		}
	}
	return nil
}

// cleanDisplayName tidies a display name and cuts it to maxNameChars. Empty is
// allowed: the room gives nameless players a guest name.
func cleanDisplayName(raw string) string {
	name := []rune(game.CleanText(raw))
	if len(name) > maxNameChars {
		name = name[:maxNameChars]
	}
	return strings.TrimSpace(string(name))
}
