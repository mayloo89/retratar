package web_test

import (
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/mayloo89/retratar/internal/mood"
)

// tagWithID returns the opening tag of the element with that id.
func tagWithID(t *testing.T, body, id string) string {
	t.Helper()
	tag := regexp.MustCompile(`<[a-z]+\s[^<>]*\bid="` + regexp.QuoteMeta(id) + `"[^<>]*>`).FindString(body)
	if tag == "" {
		t.Fatalf("body = %q, want an element with id %q", body, id)
	}
	return tag
}

// wantTargets checks that every id in an aria-describedby value is on the page.
func wantTargets(t *testing.T, body, describedBy string) {
	t.Helper()
	for id := range strings.FieldsSeq(describedBy) {
		tagWithID(t, body, id)
	}
}

// wantRejected checks that the field is marked invalid, focused, and described
// by its help, if it has one, and then by the error.
func wantRejected(t *testing.T, body, id, describedBy string) {
	t.Helper()
	tag := tagWithID(t, body, id)
	for _, want := range []string{`aria-invalid="true"`, `aria-describedby="` + describedBy + `"`, " autofocus"} {
		if !strings.Contains(tag, want) {
			t.Errorf("field = %q, want it to contain %q", tag, want)
		}
	}
	wantTargets(t, body, describedBy)
	if n := strings.Count(body, " autofocus"); n != 1 {
		t.Errorf("page has %d autofocus, want 1", n)
	}
}

// wantClean checks that nothing on the page is marked as rejected.
func wantClean(t *testing.T, body string) {
	t.Helper()
	for _, banned := range []string{"aria-invalid", "autofocus", `-error"`} {
		if strings.Contains(body, banned) {
			t.Errorf("body = %q, want no %q", body, banned)
		}
	}
}

func TestForms_LoginErrorIsTiedToTheField(t *testing.T) {
	srv, _ := newLoginServer(t)
	h := srv.Handler()

	wantClean(t, getBody(t, h, guestbookAppHost, "/login"))
	body := bodyOf(t, h, http.MethodPost, "/login", strings.NewReader(url.Values{"email": {"a@b"}}.Encode()))
	wantRejected(t, body, "email", "email-error")
}

func TestForms_ClaimErrorIsTiedToTheFieldAndKeepsTheText(t *testing.T) {
	srv, sender := newLoginServer(t)
	h := srv.Handler()
	cookie := completeLogin(t, h, guestbookAppHost, sender, srv.Config.BaseURL(), "ana@example.com")

	clean := bodyOf(t, h, http.MethodGet, "/handle", nil, cookie)
	wantClean(t, clean)
	if tag := tagWithID(t, clean, "handle"); !strings.Contains(tag, `aria-describedby="handle-help"`) ||
		!strings.Contains(tag, `autocorrect="off" autocapitalize="none" spellcheck="false"`) {
		t.Errorf("handle field = %q, want the help and no text correction", tag)
	}
	wantTargets(t, clean, "handle-help")
	if !strings.Contains(clean, "tunombre.retrat.ar") || strings.Contains(clean, "://.retrat.ar") {
		t.Errorf("claim form = %q, want the example address spelled out", clean)
	}

	submit := func(handle string) string {
		return bodyOf(t, h, http.MethodPost, "/handle",
			strings.NewReader(url.Values{"handle": {handle}, "adult": {"yes"}}.Encode()), cookie)
	}
	body := submit("Lulu")
	wantRejected(t, body, "handle", "handle-help handle-error")
	if tag := tagWithID(t, body, "handle"); !strings.Contains(tag, `value="Lulu"`) {
		t.Errorf("handle field = %q, want the typed text kept", tag)
	}

	if body = submit(`"><b>`); strings.Contains(body, "<b>") {
		t.Errorf("body = %q, want the typed text escaped", body)
	}

	_, _ = guestbookAccount(t, srv, "b@example.com", "bea")
	body = submit("bea")
	if tag := tagWithID(t, body, "handle"); !strings.Contains(tag, `value="bea"`) {
		t.Errorf("handle field = %q, want the taken address kept", tag)
	}
}

func TestForms_ClaimAdultErrorIsTiedToTheCheckbox(t *testing.T) {
	srv, sender := newLoginServer(t)
	h := srv.Handler()
	cookie := completeLogin(t, h, guestbookAppHost, sender, srv.Config.BaseURL(), "ana@example.com")

	body := bodyOf(t, h, http.MethodPost, "/handle",
		strings.NewReader(url.Values{"handle": {"ana"}}.Encode()), cookie)

	box := regexp.MustCompile(`<input type="checkbox" name="adult"[^<>]*>`).FindString(body)
	for _, want := range []string{`aria-invalid="true"`, `aria-describedby="handle-error"`, " autofocus"} {
		if !strings.Contains(box, want) {
			t.Errorf("checkbox = %q, want it to contain %q", box, want)
		}
	}
	tagWithID(t, body, "handle-error")

	field := tagWithID(t, body, "handle")
	if !strings.Contains(field, `aria-describedby="handle-help"`) {
		t.Errorf("handle field = %q, want it described by its help only", field)
	}
	if strings.Contains(field, "aria-invalid") || strings.Contains(field, "autofocus") {
		t.Errorf("handle field = %q, want it not marked as rejected", field)
	}
}

func TestForms_SignErrorIsTiedToTheField(t *testing.T) {
	srv, _ := newLoginServer(t)
	h := srv.Handler()
	_, _ = guestbookAccount(t, srv, "a@example.com", "a")
	signer, _ := guestbookAccount(t, srv, "b@example.com", "b")

	wantClean(t, bodyOf(t, h, http.MethodGet, "/sign/a", nil, signer))
	body := bodyOf(t, h, http.MethodPost, "/sign/a", signForm("   "), signer)
	wantRejected(t, body, "body", "body-help body-error")
}

func TestForms_MoodNoteErrorIsTiedToTheNote(t *testing.T) {
	srv, _ := newLoginServer(t)
	h := srv.Handler()
	cookie, _ := guestbookAccount(t, srv, "a@example.com", "a")

	wantClean(t, bodyOf(t, h, http.MethodGet, "/", nil, cookie))
	body := bodyOf(t, h, http.MethodPost, "/mood", strings.NewReader(url.Values{
		"mood_key": {string(mood.KeyFeliz)}, "note": {strings.Repeat("a", 61)},
	}.Encode()), cookie)
	wantRejected(t, body, "note", "note-help mood-error")
}

func TestForms_InvalidMoodDoesNotMarkTheNote(t *testing.T) {
	srv, _ := newLoginServer(t)
	h := srv.Handler()
	cookie, _ := guestbookAccount(t, srv, "a@example.com", "a")

	body := bodyOf(t, h, http.MethodPost, "/mood",
		strings.NewReader(url.Values{"mood_key": {"euforico"}}.Encode()), cookie)
	tagWithID(t, body, "mood-error")
	if !strings.Contains(body, `<fieldset aria-describedby="mood-error">`) {
		t.Errorf("body = %q, want the mood group described by the error", body)
	}
	field := tagWithID(t, body, "note")
	if !strings.Contains(field, `aria-describedby="note-help"`) {
		t.Errorf("note field = %q, want it described by its help only", field)
	}
	for _, banned := range []string{"aria-invalid", "autofocus"} {
		if strings.Contains(body, banned) {
			t.Errorf("body = %q, want no %q", body, banned)
		}
	}
}

func TestForms_DashboardNameErrorIsTiedToTheField(t *testing.T) {
	srv, _ := newLoginServer(t)
	h := srv.Handler()
	cookie, _ := guestbookAccount(t, srv, "a@example.com", "a")

	wantClean(t, bodyOf(t, h, http.MethodGet, "/", nil, cookie))
	body := bodyOf(t, h, http.MethodPost, "/name",
		strings.NewReader(url.Values{"name": {strings.Repeat("a", 41)}}.Encode()), cookie)
	wantRejected(t, body, "name", "name-help name-error")
}

func TestDashboard_EntryButtonsSayWhichEntry(t *testing.T) {
	srv, _ := newLoginServer(t)
	h := srv.Handler()
	cookie, a := guestbookAccount(t, srv, "a@example.com", "a")
	var want []string
	for _, handle := range []string{"b", "c"} {
		_, signer := guestbookAccount(t, srv, handle+"@example.com", handle)
		entry, err := srv.Guestbook.Sign(t.Context(), a.ID, signer.ID, "hola")
		if err != nil {
			t.Fatalf("Sign() error = %v", err)
		}
		want = append(want, "meta-"+entry.ID.String())
	}

	body := bodyOf(t, h, http.MethodGet, "/", nil, cookie)
	var got []string
	for _, m := range regexp.MustCompile(`aria-describedby="(meta-[^"]+)">Ocultar<`).FindAllStringSubmatch(body, -1) {
		got = append(got, m[1])
		tagWithID(t, body, m[1])
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("Ocultar buttons describe %v, want %v", got, want)
	}
}
