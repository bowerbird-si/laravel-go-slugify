package slugify_test

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bowerbird-si/laravel-go-slugify"
)

func TestDefaultRuleProviderCases(t *testing.T) {
	t.Parallel()

	s := slugify.Default()
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"spaces", " a  b ", "a-b"},
		{"hello", "Hello", "hello"},
		{"hello-world", "Hello World", "hello-world"},
		{"russian", "Привет мир", "privet-mir"},
		{"ukrainian", "Привіт світ", "privit-svit"},
		{"colon", "Hello: World", "hello-world"},
		{"punctuation", "H+e#l1l--o/W§o r.l:d)", "h-e-l1l-o-w-o-r-l-d"},
		{"leading-colon", ": World", "world"},
		{"trailing-bang", "Hello World!", "hello-world"},
		{"german", "Ä ä Ö ö Ü ü ẞ ß", "ae-ae-oe-oe-ue-ue-ss-ss"},
		{"accents-1", "Á À á à É È é è Ó Ò ó ò Ñ ñ Ú Ù ú ù", "a-a-a-a-e-e-e-e-o-o-o-o-n-n-u-u-u-u"},
		{"accents-2", "Â â Ê ê Ô ô Û û", "a-a-e-e-o-o-u-u"},
		{"accents-num", "Â â Ê ê Ô ô Û 1", "a-a-e-e-o-o-u-1"},
		{"superscripts-subscripts", "°¹²³⁴⁵⁶⁷⁸⁹@₀₁₂₃₄₅₆₇₈₉", "0123456789at0123456789"},
		{"nordic-mix", "Mórë thån wørds", "more-thaan-woerds"},
		{"ukrainian-ge", "Блоґ їжачка", "blog-jizhachka"},
		{"russian-soft-sign", "фильм", "film"},
		{"russian-drama", "drama", "drama"},
		{"russian-drama-cyr", "драма", "drama"},
		{"greek", "Ύπαρξη Αυτής η Σκουληκομυρμηγκότρυπα", "iparxi-autis-i-skoulikomirmigkotripa"},
		{"french", "Français Œuf où à", "francais-oeuf-ou-a"},
		{"arabic-1", "هذه هي اللغة العربية", "hthh-hy-llgh-laarby"},
		{"arabic-2", "مرحبا العالم", "mrhb-laa-lm"},
		{"dutch", "Één jaar", "een-jaar"},
		{"vietnamese-1", "tiếng việt rất khó", "tieng-viet-rat-kho"},
		{"vietnamese-2", "Nguyễn Đăng Khoa", "nguyen-dang-khoa"},
		{"burmese", "နှစ်သစ်ကူးတွင် သတ္တဝါတွေ စိတ်ချမ်းသာ ကိုယ်ကျန်းမာ၍ ကောင်းခြင်း အနန္တနှင့် ပြည့်စုံကြပါစေ", "nhitthitkutwin-thttwatwe-seikkhyaantha-koekyaanmaywae-kaungkhyin-anntnhin-pyisonkypase"},
		{"polish-1", "Zażółć żółcią gęślą jaźń", "zazolc-zolcia-gesla-jazn"},
		{"polish-2", "Mężny bądź chroń pułk twój i sześć flag", "mezny-badz-chron-pulk-twoj-i-szesc-flag"},
		{"georgian", "ერთი ორი სამი ოთხი ხუთი", "erti-ori-sami-otkhi-khuti"},
		{"hindi", "अ ऒ न द", "a-oii-na-tha"},
		{"norwegian", "Æ Ø Å æ ø å", "ae-oe-aa-ae-oe-aa"},
		{"long-german", strings.Repeat("Übergrößenträger", 1000), strings.Repeat("uebergroessentraeger", 1000)},
		{"long-emoji", strings.Repeat("my🎉", 5000), strings.TrimSuffix(strings.Repeat("my-", 5000), "-")},
		{"long-flag", strings.Repeat("hi🇦🇹", 5000), strings.TrimSuffix(strings.Repeat("hi-", 5000), "-")},
		{"croatian-default", "Č Ć Ž Š Đ č ć ž š đ", "c-c-z-s-d-c-c-z-s-d"},
		{"lithuanian-default", "Ą Č Ę Ė Į Š Ų Ū Ž ą č ę ė į š ų ū ž", "a-c-e-e-i-s-u-u-z-a-c-e-e-i-s-u-u-z"},
		{"yiddish", "יאַן אַ טאָן יאָ אי רבֿ גיב דו האַװ האַוו יױרן יוירן אַזױ אַזוי יום־כּיפּור חנוכּה יײַכל מײַן בלײך ניי יע ייִדיש פֿליִען צוך סם פ קץ תּורת־אמת", "yan-a-ton-yo-i-rv-gib-du-hav-hav-yoyrn-yoyrn-azoy-azoy-yum-kipur-khnukh-yaykhl-mayn-bleykh-ney-ye-yidish-flien-tsukh-sm-ph-kts-turs-ms"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := s.Slugify(tc.in); got != tc.want {
				t.Errorf("Slugify(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestActivatedLanguageRuleSets(t *testing.T) {
	t.Parallel()

	cases := []struct {
		ruleset string
		in      string
		want    string
	}{
		{"azerbaijani", "əöüğşçı", "eougsci"},
		{"azerbaijani", "Fərhad Səfərov", "ferhad-seferov"},
		{"croatian", "Č Ć Ž Š Đ č ć ž š đ", "c-c-z-s-dj-c-c-z-s-dj"},
		{"danish", "Æ æ Ø ø Å å É é", "ae-ae-oe-oe-aa-aa-e-e"},
		{"romanian", "ă î â ş ș ţ ț Ă Î Â Ş Ș Ţ Ț", "a-i-a-s-s-t-t-a-i-a-s-s-t-t"},
		{"serbian", "А Б В Г Д Ђ Е Ж З И Ј К Л Љ М Н Њ О П Р С Т Ћ У Ф Х Ц Ч Џ Ш а б в г д ђ е ж з и ј к л љ м н њ о п р с т ћ у ф х ц ч џ ш Š Đ Ž Ć Č š đ ž ć č", "a-b-v-g-d-dj-e-z-z-i-j-k-l-lj-m-n-nj-o-p-r-s-t-c-u-f-h-c-c-dz-s-a-b-v-g-d-dj-e-z-z-i-j-k-l-lj-m-n-nj-o-p-r-s-t-c-u-f-h-c-c-dz-s-s-dj-z-c-c-s-dj-z-c-c"},
		{"slovak", "Á Ä Č Ď É Í Ĺ Ľ Ň Ó Ô Ŕ Š Ť Ú Ý Ž á ä č ď é í ĺ ľ ň ó ô ŕ š ť ú ý ž", "a-a-c-d-e-i-l-l-n-o-o-r-s-t-u-y-z-a-a-c-d-e-i-l-l-n-o-o-r-s-t-u-y-z"},
		{"lithuanian", "Ą Č Ę Ė Į Š Ų Ū Ž ą č ę ė į š ų ū ž", "a-c-e-e-i-s-u-u-z-a-c-e-e-i-s-u-u-z"},
		{"estonian", "Š Ž Õ Ä Ö Ü š ž õ ä ö ü", "s-z-o-a-o-u-s-z-o-a-o-u"},
		{"hungarian", "Á É Í Ó Ö Ő Ú Ü Ű á é í ó ö ő ú ü ű", "a-e-i-o-o-o-u-u-u-a-e-i-o-o-o-u-u-u"},
		{"macedonian", "Ѓезвето беше полно со црно кафе. Ѕ ѕ s", "gjezveto-beshe-polno-so-crno-kafe-dz-dz-s"},
		{"chinese", "活动日起", "huodongriqi"},
		{"turkmen", "Ç Ä Ž Ň Ö Ş Ü Ý ç ä ž ň ö ş ü ý", "c-a-z-n-o-s-u-y-c-a-z-n-o-s-u-y"},
		{"turkish", "Ä ä Ö ö Ü ü Ş ş Ğ ğ Ç ç İ ı", "ae-ae-o-o-u-u-s-s-g-g-c-c-i-i"},
		{"austrian", "Ä ä Ö ö Ü ü ß", "ae-ae-oe-oe-ue-ue-ss"},
		{"french", "É è ê ë Ç ç Œ œ Æ æ", "e-e-e-e-c-c-oe-oe-ae-ae"},
		{"italian", "À È É Ì Ò Ù à è é ì ò ù", "a-e-e-i-o-u-a-e-e-i-o-u"},
		{"swedish", "Å Ä Ö å ä ö", "a-a-o-a-a-o"},
		{"portuguese-brazil", "Á À Â Ã Ç É Ê Í Ó Ô Õ Ú á à â ã ç é ê í ó ô õ ú", "a-a-a-a-c-e-e-i-o-o-o-u-a-a-a-a-c-e-e-i-o-o-o-u"},
		{"bulgarian", "България Щ щ Ъ ъ Ю ю Я я", "balgaria-sht-sht-a-a-iu-iu-ia-ia"},
		{"esperanto", "Ĉ Ĝ Ĥ Ĵ Ŝ Ŭ ĉ ĝ ĥ ĵ ŝ ŭ", "cx-gx-hx-jx-sx-ux-cx-gx-hx-jx-sx-ux"},
		{"persian", "پ چ ژ گ فارسی", "p-ch-zh-g-farsy"},
		{"korean", "한국어", "hangukeo"},
		{"gujarati", "ગુજરાતી", "ga-jara-ta"},
		{"chinese", "藏阿", "zange"},
		{"custom-fonts", "𝐚 𝐛 𝐜 Ⓐ Ⓑ Ⓒ 𝔞 𝔟 𝔠", "a-b-c-a-b-c-a-b-c"},
	}

	for _, tc := range cases {
		t.Run(tc.ruleset, func(t *testing.T) {
			t.Parallel()
			s := slugify.Default()
			if err := s.ActivateRuleSet(tc.ruleset); err != nil {
				t.Fatalf("ActivateRuleSet(%q): %v", tc.ruleset, err)
			}
			if got := s.Slugify(tc.in); got != tc.want {
				t.Errorf("ruleset %q on %q = %q, want %q", tc.ruleset, tc.in, got, tc.want)
			}
		})
	}
}

func TestCzechOnlyRuleset(t *testing.T) {
	t.Parallel()
	s, err := slugify.New(slugify.WithRuleSets("czech"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	want := "a-e-i-o-u-y-a-e-i-o-u-y"
	if got := s.Slugify("Á É Í Ó Ú Ý á é í ó ú ý"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAddRuleAndAddRules(t *testing.T) {
	t.Parallel()
	s, err := slugify.New(slugify.WithRuleSets())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if s.AddRule("X", "y") != s {
		t.Fatal("AddRule must return receiver")
	}
	if got := s.Slugify("X"); got != "y" {
		t.Errorf("got %q, want %q", got, "y")
	}
	// Empty key must be ignored, matching PHP strtr().
	s.AddRule("", "ignored")
	if got := s.Slugify("abc"); got != "abc" {
		t.Errorf("empty key mutated output: got %q", got)
	}
	if s.AddRules(map[string]string{"x": "y", "a": "b"}) != s {
		t.Fatal("AddRules must return receiver")
	}
	if got := s.Slugify("xa"); got != "yb" {
		t.Errorf("got %q, want %q", got, "yb")
	}
}

func TestSeparatorAndTrim(t *testing.T) {
	t.Parallel()

	s, err := slugify.New(slugify.WithSeparator("__"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := s.Slugify("file name"); got != "file__name" {
		t.Errorf("got %q, want file__name", got)
	}
	if got := s.Slugify("file name", "_"); got != "file_name" {
		t.Errorf("per-call separator: got %q, want file_name", got)
	}

	def := slugify.Default()
	trimCases := []struct {
		in   string
		opts []slugify.Option
		want string
	}{
		{"alpha beta", []slugify.Option{slugify.WithSeparator("ab")}, "alphaabbeta"},
		{"alpha", []slugify.Option{slugify.WithSeparator("ab")}, "alpha"},
		{"beta", []slugify.Option{slugify.WithSeparator("ab")}, "beta"},
		{"!alpha beta!", []slugify.Option{slugify.WithSeparator("ab")}, "alphaabbeta"},
		{"!!!", []slugify.Option{slugify.WithSeparator("ab")}, ""},
		{"", []slugify.Option{slugify.WithSeparator("ab")}, ""},
		{"!alpha beta!", []slugify.Option{slugify.WithSeparator("ab"), slugify.WithTrim(false)}, "abalphaabbetaab"},
		{"!alpha beta!", []slugify.Option{slugify.WithSeparator("..")}, "alpha..beta"},
		{"!alpha beta!", []slugify.Option{slugify.WithSeparator("")}, "alphabeta"},
		{"file name ", []slugify.Option{slugify.WithTrim(false)}, "file-name-"},
		{"a b", []slugify.Option{slugify.WithSeparator("$")}, "a$b"},
	}
	for _, tc := range trimCases {
		got, err := def.SlugifyWithOptions(tc.in, tc.opts...)
		if err != nil {
			t.Fatalf("SlugifyWithOptions(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("SlugifyWithOptions(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestOptionsLowercaseRegexpStripTags(t *testing.T) {
	t.Parallel()

	s := slugify.Default()

	// Lowercase false
	got, err := s.SlugifyWithOptions("FILE NAME", slugify.WithLowercase(false))
	if err != nil || got != "FILE-NAME" {
		t.Errorf("lowercase=false: got (%q, %v), want (FILE-NAME, nil)", got, err)
	}

	// Custom PCRE regexp keeping dots
	sDots, err := slugify.New(slugify.WithRegexpPattern(`/([^a-z0-9.]|-)+/`))
	if err != nil {
		t.Fatalf("New dots regexp: %v", err)
	}
	if got := sDots.Slugify("File Name.tar.gz"); got != "file-name.tar.gz" {
		t.Errorf("dots regexp: got %q, want file-name.tar.gz", got)
	}

	// Custom Go *regexp.Regexp
	sGoRe, err := slugify.New(slugify.WithRegexp(regexp.MustCompile(`([^a-z0-9.()]|-)+`)))
	if err != nil {
		t.Fatalf("New Go regexp: %v", err)
	}
	if got := sGoRe.Slugify("name(1)"); got != "name(1)" {
		t.Errorf("Go regexp: got %q, want name(1)", got)
	}

	// lowercase_after_regexp with lookaround PCRE regexp
	camelPattern := `/(?<=[[:^upper:]])(?=[[:upper:]])/`
	before, err := s.SlugifyWithOptions("FooBar",
		slugify.WithRegexpPattern(camelPattern),
		slugify.WithLowercase(true),
		slugify.WithLowercaseAfterRegexp(false),
		slugify.WithSeparator("_"),
	)
	if err != nil || before != "foobar" {
		t.Errorf("lowercase_after_regexp=false: got (%q, %v), want (foobar, nil)", before, err)
	}
	after, err := s.SlugifyWithOptions("FooBar",
		slugify.WithRegexpPattern(camelPattern),
		slugify.WithLowercase(true),
		slugify.WithLowercaseAfterRegexp(true),
		slugify.WithSeparator("_"),
	)
	if err != nil || after != "foo_bar" {
		t.Errorf("lowercase_after_regexp=true: got (%q, %v), want (foo_bar, nil)", after, err)
	}

	// strip_tags
	html := `<p>file</p><!-- foo --> <a href="#bar">name</a>`
	if got := s.Slugify(html); got != "p-file-p-foo-a-href-bar-name-a" {
		t.Errorf("strip_tags=false: got %q", got)
	}
	stripped, err := s.SlugifyWithOptions(html, slugify.WithStripTags(true))
	if err != nil || stripped != "file-name" {
		t.Errorf("strip_tags=true: got (%q, %v), want (file-name, nil)", stripped, err)
	}
	unclosed, err := s.SlugifyWithOptions("<file name", slugify.WithStripTags(true))
	if err != nil || unclosed != "" {
		t.Errorf("strip_tags unclosed: got (%q, %v), want (\"\", nil)", unclosed, err)
	}
	ltSpace, err := s.SlugifyWithOptions("a < b and c > d", slugify.WithStripTags(true))
	if err != nil || ltSpace != "a-b-and-c-d" {
		t.Errorf("strip_tags ltSpace: got (%q, %v), want (a-b-and-c-d, nil)", ltSpace, err)
	}
	quoted, err := s.SlugifyWithOptions(`<a title="a > b">link</a><?php echo ">"; ?>`, slugify.WithStripTags(true))
	if err != nil || quoted != "link" {
		t.Errorf("strip_tags quoted+php: got (%q, %v), want (link, nil)", quoted, err)
	}
}

func TestPerCallRuleSetDoesNotMutateInstance(t *testing.T) {
	t.Parallel()

	s := slugify.Default()
	got, err := s.SlugifyWithOptions("für", slugify.WithRuleSet("turkish"))
	if err != nil || got != "fur" {
		t.Fatalf("per-call turkish: got (%q, %v), want (fur, nil)", got, err)
	}
	if got := s.Slugify("für"); got != "fuer" {
		t.Errorf("instance mutated: got %q, want fuer", got)
	}
}

func TestRuleProviders(t *testing.T) {
	t.Parallel()

	// DefaultRuleProvider
	dp := slugify.NewDefaultRuleProvider()
	if got := dp.RuleSets(); len(got) != 41 {
		t.Fatalf("expected 41 built-in rulesets, got %d", len(got))
	}
	if !slices.Contains(slugify.DefaultRuleSets(), "german") {
		t.Error("DefaultRuleSets missing german")
	}
	if _, err := dp.Rules("does-not-exist"); !errors.Is(err, slugify.ErrUnknownRuleSet) {
		t.Errorf("expected ErrUnknownRuleSet, got %v", err)
	}

	// FileRuleProvider on disk
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "german.json"), []byte(`{"ä": "a"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.json"), []byte(`not-json`), 0o600); err != nil {
		t.Fatal(err)
	}
	fp := slugify.NewFileRuleProvider(dir)
	rules, err := fp.Rules("german")
	if err != nil || rules["ä"] != "a" {
		t.Fatalf("FileRuleProvider german: got (%v, %v)", rules, err)
	}
	if _, err := fp.Rules("missing"); !errors.Is(err, slugify.ErrUnknownRuleSet) {
		t.Errorf("missing file: got %v, want ErrUnknownRuleSet", err)
	}
	if _, err := fp.Rules("bad"); !errors.Is(err, slugify.ErrInvalidRuleFile) {
		t.Errorf("bad json: got %v, want ErrInvalidRuleFile", err)
	}
	for _, unsafe := range []string{"", ".", "..", "../secret", "a/b", `a\b`, "a\x00b"} {
		if _, err := fp.Rules(unsafe); !errors.Is(err, slugify.ErrInvalidRuleFile) {
			t.Errorf("unsafe ruleset %q: got %v, want ErrInvalidRuleFile", unsafe, err)
		}
	}

	// FileRuleProvider on fs.FS
	fsp := slugify.NewFSRuleProvider(fstest.MapFS{
		"austrian.json": &fstest.MapFile{Data: []byte(`{"ß": "sz"}`)},
	})
	s, err := slugify.New(slugify.WithRuleProvider(fsp), slugify.WithRuleSets("austrian"))
	if err != nil {
		t.Fatalf("New with FSRuleProvider: %v", err)
	}
	if got := s.Slugify("Straße"); got != "strasze" {
		t.Errorf("got %q, want strasze", got)
	}

	// MapRuleProvider
	mp := slugify.NewMapRuleProvider(map[string]map[string]string{
		"esperanto": {"ĉ": "cx"},
	})
	ms, err := slugify.New(slugify.WithRuleProvider(mp), slugify.WithRuleSets())
	if err != nil {
		t.Fatalf("New with MapRuleProvider: %v", err)
	}
	if err := ms.ActivateRuleSet("esperanto"); err != nil {
		t.Fatalf("ActivateRuleSet: %v", err)
	}
	if got := ms.Slugify("serĉi"); got != "sercxi" {
		t.Errorf("got %q, want sercxi", got)
	}
}

func TestValidationErrors(t *testing.T) {
	t.Parallel()

	if _, err := slugify.New(slugify.WithRegexpPattern("")); !errors.Is(err, slugify.ErrInvalidRegexp) {
		t.Errorf("empty pattern: got %v, want ErrInvalidRegexp", err)
	}
	if _, err := slugify.New(slugify.WithRegexpPattern("/foo/z")); !errors.Is(err, slugify.ErrInvalidRegexp) {
		t.Errorf("invalid modifier: got %v, want ErrInvalidRegexp", err)
	}
	if _, err := slugify.New(slugify.WithRegexpPattern("/[unclosed/")); !errors.Is(err, slugify.ErrInvalidRegexp) {
		t.Errorf("unclosed class: got %v, want ErrInvalidRegexp", err)
	}
	if _, err := slugify.New(slugify.WithRuleSets("nonexistent")); !errors.Is(err, slugify.ErrUnknownRuleSet) {
		t.Errorf("unknown ruleset: got %v, want ErrUnknownRuleSet", err)
	}

	s, err := slugify.New(slugify.WithMaxInputBytes(5))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := s.SlugifyWithOptions("123456"); !errors.Is(err, slugify.ErrInputTooLong) {
		t.Errorf("max input bytes: got %v, want ErrInputTooLong", err)
	}
	if got := s.Slugify("12345"); got != "12345" {
		t.Errorf("within max input bytes: got %q", got)
	}
}

func TestConcurrencyAndClone(t *testing.T) {
	t.Parallel()

	base := slugify.Default()
	cloned := base.Clone()
	cloned.AddRule("ä", "custom")
	if got := base.Slugify("ä"); got != "ae" {
		t.Fatalf("Clone mutation leaked to base: got %q", got)
	}
	if got := cloned.Slugify("ä"); got != "custom" {
		t.Fatalf("Clone mutation missing: got %q", got)
	}

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for range 50 {
				if id%2 == 0 {
					_ = base.Slugify("Hällo Wörld")
					_, _ = base.SlugifyWithOptions("für", slugify.WithRuleSet("turkish"))
				} else {
					base.AddRule("x", "x")
				}
			}
		}(i)
	}
	wg.Wait()
}

type statefulRuleProvider struct {
	calls int
	rules map[string]map[string]string
}

func (p *statefulRuleProvider) Rules(ruleset string) (map[string]string, error) {
	p.calls++
	r, ok := p.rules[ruleset]
	if !ok {
		return nil, slugify.ErrUnknownRuleSet
	}
	return r, nil
}

func TestReviewPortRegressionCases(t *testing.T) {
	t.Parallel()

	// 1. Delimiter escaping when delimiter is regex metacharacter '|'.
	noRules, err := slugify.New(slugify.WithRuleSets())
	if err != nil {
		t.Fatal(err)
	}
	if got, err := noRules.SlugifyWithOptions("xa|b y", slugify.WithRegexpPattern(`|a\|b|`)); err != nil || got != "x- y" {
		t.Errorf("pipe delimiter escaping: got (%q, %v), want (%q, nil)", got, err, "x- y")
	}

	// 2. PCRE /u Unicode shorthands (\d matches Arabic-Indic digit ٣, /uU works, \w matches ²).
	if got, err := noRules.SlugifyWithOptions("a٣b", slugify.WithRegexpPattern(`/\d+/u`)); err != nil || got != "a-b" {
		t.Errorf("unicode \\d+/u: got (%q, %v), want (%q, nil)", got, err, "a-b")
	}
	if got, err := noRules.SlugifyWithOptions("a1b", slugify.WithRegexpPattern(`/\d+/uU`)); err != nil || got != "a-b" {
		t.Errorf("unicode \\d+/uU: got (%q, %v), want (%q, nil)", got, err, "a-b")
	}
	if got, err := noRules.SlugifyWithOptions("a²b", slugify.WithRegexpPattern(`/\w/u`), slugify.WithTrim(false)); err != nil || got != "---" {
		t.Errorf("unicode \\w/u on a²b: got (%q, %v), want (%q, nil)", got, err, "---")
	}

	// 3. strip_tags nested '<' and '>' pairs match PHP strip_tags().
	stripCases := []struct {
		in   string
		want string
	}{
		{"a<b<c>>d", "ad"},
		{"a<<b>c", "a"},
		{"a<<b>>c", "ac"},
		{"a<b<c>d>e", "ae"},
		{"a<b <c> d>e", "ae"},
		{"a<b<<c>>>d", "ad"},
		{"a<b<c>d", "a"},
	}
	for _, tc := range stripCases {
		got, err := noRules.SlugifyWithOptions(tc.in, slugify.WithStripTags(true))
		if err != nil || got != tc.want {
			t.Errorf("strip_tags(%q) = (%q, %v), want (%q, nil)", tc.in, got, err, tc.want)
		}
	}

	// 4. Unicode Final_Sigma ignores Case_Ignorable characters such as apostrophe.
	if got, err := noRules.SlugifyWithOptions("A'Σ", slugify.WithRegexpPattern(`/Z/`)); err != nil || got != "a'ς" {
		t.Errorf("final sigma with apostrophe: got (%q, %v), want (%q, nil)", got, err, "a'ς")
	}

	// 5. Literal "$1" separator stays literal in both RE2 and regexp2 engines even with capture group 1.
	if got, err := noRules.SlugifyWithOptions("a b", slugify.WithRegexpPattern(`/( )/`), slugify.WithSeparator("$1")); err != nil || got != "a$1b" {
		t.Errorf("RE2 literal $1 separator: got (%q, %v), want (%q, nil)", got, err, "a$1b")
	}
	if got, err := noRules.SlugifyWithOptions("aBc",
		slugify.WithRegexpPattern(`/(?<=[[:^upper:]])(B)/`),
		slugify.WithLowercaseAfterRegexp(true),
		slugify.WithSeparator("$1"),
	); err != nil || got != "a$1c" {
		t.Errorf("regexp2 literal $1 separator with capture group: got (%q, %v), want (%q, nil)", got, err, "a$1c")
	}

	// 6. Backtracking regex timeout returns ErrRegexpTimeout.
	timeoutSlug, err := slugify.New(
		slugify.WithRuleSets(),
		slugify.WithRegexpPattern(`/(?=a)(a+)+$/`),
		slugify.WithRegexpTimeout(time.Nanosecond),
	)
	if err != nil {
		t.Fatalf("New backtracking regexp: %v", err)
	}
	if _, err := timeoutSlug.SlugifyWithOptions(strings.Repeat("a", 40) + "!"); !errors.Is(err, slugify.ErrRegexpTimeout) {
		t.Errorf("expected ErrRegexpTimeout, got %v", err)
	}

	// 7. WithRuleSet("") clears a configured overlay.
	withOverlay, err := slugify.New(slugify.WithRuleSet("turkish"))
	if err != nil {
		t.Fatal(err)
	}
	if got := withOverlay.Slugify("für"); got != "fur" {
		t.Fatalf("configured overlay: got %q, want fur", got)
	}
	if got, err := withOverlay.SlugifyWithOptions("für", slugify.WithRuleSet("")); err != nil || got != "fuer" {
		t.Errorf("clearing overlay with WithRuleSet(\"\"): got (%q, %v), want (fuer, nil)", got, err)
	}

	// 8. Concurrent per-call overlays serialize access to a stateful custom RuleProvider.
	sp := &statefulRuleProvider{
		rules: map[string]map[string]string{
			"custom": {"ä": "a"},
		},
	}
	customSlug, err := slugify.New(slugify.WithRuleProvider(sp), slugify.WithRuleSets())
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 25 {
				got, err := customSlug.SlugifyWithOptions("Hällo", slugify.WithRuleSet("custom"))
				if err != nil || got != "hallo" {
					t.Errorf("concurrent overlay: got (%q, %v), want (hallo, nil)", got, err)
				}
			}
		}()
	}
	wg.Wait()
	if sp.calls != 200 {
		t.Errorf("expected 200 provider calls, got %d", sp.calls)
	}

	// 9. A recovered panic in a custom RuleProvider must not leave providerMu locked.
	panicProv := &panicOnceProvider{}
	panicSlug, err := slugify.New(slugify.WithRuleProvider(panicProv), slugify.WithRuleSets())
	if err != nil {
		t.Fatal(err)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("expected first overlay call to panic")
			}
		}()
		_, _ = panicSlug.SlugifyWithOptions("Hällo", slugify.WithRuleSet("boom"))
	}()
	if got, err := panicSlug.SlugifyWithOptions("Hällo", slugify.WithRuleSet("ok")); err != nil || got != "hallo" {
		t.Errorf("call after recovered provider panic: got (%q, %v), want (hallo, nil)", got, err)
	}
}

type panicOnceProvider struct {
	panicked bool
}

func (p *panicOnceProvider) Rules(ruleset string) (map[string]string, error) {
	if !p.panicked {
		p.panicked = true
		panic("provider boom")
	}
	return map[string]string{"ä": "a"}, nil
}
