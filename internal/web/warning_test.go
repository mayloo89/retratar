package web_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
)

const (
	colourWarning = "Ojo: con estos colores, el texto de tu página casi no se ve."
	dashWarning   = `<p class="warn" id="style-warn">` + colourWarning + `</p>`
	barWarning    = `<p class="pv-warn" id="pv-warn">` + colourWarning + `</p>`
	barPublish    = `<button class="pv-publish" name="action" value="publish" aria-describedby="pv-warn">Publicar</button>`
	warnedPublish = `value="publish" aria-describedby="style-warn">Publicar</button>`
)

var styleFoldOpenRE = regexp.MustCompile(`id="estilo">[\s\S]*?<details class="fold" open>`)

// greyOnGrey is the clash audit 32 #14 measured at 1.26:1.
func greyOnGrey() map[string]*string {
	return with("c_text", "#777777", "c_sheet", "#888888")
}

func (e *photoEnv) styleAction(t *testing.T, c *http.Cookie, action string, set map[string]*string) string {
	t.Helper()
	f := styleForm("none", set)
	f.Set("action", action)
	r := e.form(t, c, "/style", f)
	wantStatus(t, r, http.StatusOK)
	return string(r.Body)
}

func TestColourWarning_Dashboard(t *testing.T) {
	e := newPhotoEnv(t)
	c := e.signUp(t, "ana@example.com", "ana", false)

	body := e.home(t, c)
	if strings.Contains(body, "Ojo:") || strings.Contains(body, "style-warn") {
		t.Error("the default style is warned about")
	}

	body = e.styleAction(t, c, "edit", greyOnGrey())
	wantContains(t, body, dashWarning, warnedPublish)
	if strings.Contains(body, `role="alert"`) {
		t.Error("the warning is announced as an error")
	}

	e.publish(t, c, "none", greyOnGrey())
	if n := e.styleRows(t); n != 1 {
		t.Fatalf("page_styles rows = %d, want 1: the warning never blocks publishing", n)
	}
	st, err := e.srv.Users.GetStyle(t.Context(), mustID(t, e, "ana"))
	if err != nil || st.Colors["text"] != "#777777" || st.Colors["sheet"] != "#888888" {
		t.Fatalf("stored = %+v, %v, want the published greys", st, err)
	}

	body = e.home(t, c)
	wantContains(t, body, dashWarning, warnedPublish)
	if !styleFoldOpenRE.MatchString(body) {
		t.Error("a stored unreadable style leaves the fold closed, hiding the warning")
	}

	// The box shows the draft, so a readable one clears the warning.
	body = e.styleAction(t, c, "edit", nil)
	if strings.Contains(body, "Ojo:") || strings.Contains(body, "style-warn") {
		t.Error("a readable draft over an unreadable stored style is warned about")
	}
}

func TestColourWarning_PreviewAndPublicPage(t *testing.T) {
	e := newPhotoEnv(t)
	c := e.signUp(t, "ana@example.com", "ana", false)

	if body := e.styleAction(t, c, "preview", nil); strings.Contains(body, "Ojo:") || strings.Contains(body, "pv-warn") {
		t.Error("the preview of the default style is warned about")
	}
	wantContains(t, e.styleAction(t, c, "preview", greyOnGrey()), barWarning, barPublish)

	e.publish(t, c, "none", greyOnGrey())
	r := getReply(t, e, anaHost, "/")
	wantStatus(t, r, http.StatusOK)
	if body := string(r.Body); strings.Contains(body, "Ojo:") || strings.Contains(body, "pv-warn") {
		t.Error("the public page carries the owner's warning")
	}
}
