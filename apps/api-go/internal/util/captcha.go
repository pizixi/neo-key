package util

import "github.com/mojocn/base64Captcha"

type CaptchaResult struct {
	CaptchaID    string `json:"captcha_id"`
	CaptchaImage string `json:"captcha_image"`
}

type CaptchaUtil struct {
	captcha *base64Captcha.Captcha
}

func NewCaptchaUtil() *CaptchaUtil {
	driver := base64Captcha.NewDriverDigit(40, 150, 4, 0.7, 80)
	store := base64Captcha.NewMemoryStore(10240, 5*60)
	return &CaptchaUtil{
		captcha: base64Captcha.NewCaptcha(driver, store),
	}
}

func (c *CaptchaUtil) Generate() (CaptchaResult, error) {
	id, b64s, _, err := c.captcha.Generate()
	if err != nil {
		return CaptchaResult{}, err
	}
	return CaptchaResult{
		CaptchaID:    id,
		CaptchaImage: "data:image/png;base64," + b64s,
	}, nil
}

func (c *CaptchaUtil) Verify(id, answer string) bool {
	return c.captcha.Verify(id, answer, true)
}
