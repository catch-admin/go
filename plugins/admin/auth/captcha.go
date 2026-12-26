package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image/color"
	"math/big"
	"strings"
	"time"

	captcha "github.com/mojocn/base64Captcha"
	"go.laravel.com/cache"

	"plugins/internal/settings"
)

const (
	captchaPrefix  = "admin:captcha:"
	captchaLetters = "ABCDEFGHKLMNPRSTUVXYZ"
	mixedDigits    = "23456789"
	mixedAlphabet  = captchaLetters + mixedDigits
)

type Captcha struct {
	Image  string `json:"image"`
	answer string
}

// Parse the embedded fonts once. Each render uses its own copy of the driver.
var captchaFonts = map[string]*captcha.DriverString{
	"sans": (&captcha.DriverString{Fonts: []string{"wqy-microhei.ttc"}}).ConvertFonts(),
	"hand": (&captcha.DriverString{Fonts: []string{"Comismsh.ttf"}}).ConvertFonts(),
	"bold": (&captcha.DriverString{Fonts: []string{"chromohv.ttf"}}).ConvertFonts(),
}

var captchaLines = map[string]int{
	"slim":   captcha.OptionShowSlimeLine,
	"sine":   captcha.OptionShowSineLine,
	"hollow": captcha.OptionShowHollowLine,
}

var captchaModes = map[string]struct {
	alphabet  string
	cellWidth int
}{
	"digits":  {"0123456789", 56},
	"letters": {captchaLetters, 64},
	"mixed":   {mixedAlphabet, 64},
}

func NewCaptcha(options settings.Captcha) (Captcha, error) {
	mode, ok := captchaModes[options.Type]
	font := captchaFonts[options.Font]
	if !ok || font == nil || options.Length < 4 || options.Length > 6 {
		return Captcha{}, errors.New("invalid captcha settings")
	}
	driver := *font
	driver.Width, driver.Height = max(232, mode.cellWidth*options.Length), 100
	driver.NoiseCount = options.Noise
	for _, line := range options.Lines {
		driver.ShowLineOptions |= captchaLines[line]
	}
	if options.Background != "random" {
		rgb, err := hex.DecodeString(strings.TrimPrefix(options.Background, "#"))
		if err != nil || len(rgb) != 3 {
			return Captcha{}, errors.New("invalid captcha background")
		}
		driver.BgColor = &color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}
	}

	answer, err := captchaAnswer(mode.alphabet, options.Length)
	if err != nil {
		return Captcha{}, err
	}
	image, err := driver.DrawCaptcha(answer)
	if err != nil {
		return Captcha{}, err
	}
	return Captcha{Image: image.EncodeB64string(), answer: answer}, nil
}

// DriverString uses math/rand for answers. Only use it for drawing.
func captchaAnswer(alphabet string, length int) (string, error) {
	limit := big.NewInt(int64(len(alphabet)))
	answer := make([]byte, length)
	for {
		for i := range answer {
			n, err := rand.Int(rand.Reader, limit)
			if err != nil {
				return "", err
			}
			answer[i] = alphabet[n.Int64()]
		}
		text := string(answer)
		if alphabet != mixedAlphabet || (strings.ContainsAny(text, captchaLetters) && strings.ContainsAny(text, mixedDigits)) {
			return text, nil
		}
	}
}

func (c Captcha) Store(ctx context.Context, ttl time.Duration) (string, error) {
	id := rand.Text()
	return id, cache.Put(ctx, captchaPrefix+id, c.answer, ttl)
}

func VerifyCaptcha(ctx context.Context, id, answer string) (bool, error) {
	key := captchaPrefix + id
	// Pull reads and deletes separately. Serialize attempts for the same challenge.
	var valid bool
	acquired, err := cache.Lock(key+":lock", 10*time.Second).Run(ctx, func(ctx context.Context) error {
		expected, ok, err := cache.Pull[string](ctx, key)
		valid = ok && expected == strings.ToUpper(answer)
		return err
	})
	return acquired && valid, err
}
