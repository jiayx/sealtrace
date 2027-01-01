package core

import (
	"errors"
	"regexp"
	"time"

	"github.com/gmrtd/gmrtd/bac"
	"github.com/gmrtd/gmrtd/document"
	"github.com/gmrtd/gmrtd/iso7816"
	"github.com/gmrtd/gmrtd/pace"
	"github.com/gmrtd/gmrtd/password"
)

// Tag is implemented by Core NFC and Android IsoDep. Exchange returns an
// R-APDU including SW1/SW2, or nil on cancellation, timeout or lost contact.
type Tag interface {
	Exchange(command []byte) []byte
	Progress(stage string)
}

type link struct {
	tag  Tag
	lost bool
}

func (l *link) Transceive(_, _, _, _ int, _ []byte, _ int, command []byte) []byte {
	if l.lost {
		return nil
	}
	response := l.tag.Exchange(command)
	if len(response) < 2 {
		l.lost = true
		return nil
	}
	return response
}

var numberPattern = regexp.MustCompile(`^[A-Z0-9]{9}$`)

func ValidNumber(value string) bool { return numberPattern.MatchString(value) }

var datePattern = regexp.MustCompile(`^[0-9]{6}$`)

func ValidDate(value string) bool {
	if !datePattern.MatchString(value) {
		return false
	}
	_, err := time.Parse("20060102", "20"+value)
	return err == nil
}

// Read establishes a protected session and reads EF.SOD. Call on a worker
// thread. No network request is performed while the tag is in use.
func Read(tag Tag, number, birth, expiry string) (result *Scan) {
	transport := &link{tag: tag}
	defer func() {
		if recover() != nil {
			result = failure("invalidSod")
		}
		if transport.lost {
			result = failure("interrupted")
		}
	}()
	if tag == nil || !ValidNumber(number) || !ValidDate(birth) || !ValidDate(expiry) {
		return failure("invalidInput")
	}
	key, err := password.NewPasswordMrzi(number, birth, expiry)
	if err != nil {
		return failure("invalidInput")
	}
	nfc := iso7816.NewNfcSession(transport)
	nfc.SetMaxLe(224)
	tag.Progress("access")
	// iOS may already have selected the applet. Some passports reject
	// SELECT MF, which is optional. A transport loss always stops the scan.
	_ = nfc.SelectMF()
	access, err := nfc.ReadFile(0x011C)
	if err != nil {
		return failure("notPassport")
	}
	var doc document.Document
	doc.Mf.CardAccess, err = document.NewCardAccess(access)
	if err != nil {
		return failure("notPassport")
	}
	// Some CardAccess files advertise other protocols but no PACE.
	if access := doc.Mf.CardAccess; access != nil && access.SecurityInfos != nil && len(access.SecurityInfos.PaceInfos) > 0 {
		_, _, err = pace.NewPace(nfc, &doc, key).DoPACE()
		if err != nil && !errors.Is(err, pace.ErrPACEUnsupportedLocally) {
			// Do not downgrade after an actual PACE exchange fails.
			return failure("accessDenied")
		}
	}
	selected, err := nfc.SelectAid([]byte{0xA0, 0x00, 0x00, 0x02, 0x47, 0x10, 0x01})
	if err != nil || !selected {
		return failure("notPassport")
	}
	protocol := "PACE"
	if nfc.SM() == nil {
		protocol = "BAC"
		if _, err := bac.NewBAC(nfc, &doc, key).DoBAC(); err != nil || nfc.SM() == nil {
			return failure("accessDenied")
		}
	}
	tag.Progress("reading")
	sod, err := nfc.ReadFile(0x011D)
	if err != nil || len(sod) == 0 {
		return failure("invalidSod")
	}
	tag.Progress("verifying")
	authorities, err := trusted()
	if err != nil {
		return failure("trustError")
	}
	return authorities.signer(sod, protocol)
}
