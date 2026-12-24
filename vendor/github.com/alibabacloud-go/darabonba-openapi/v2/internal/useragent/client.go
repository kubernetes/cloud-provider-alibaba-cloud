package useragent

import (
	"os"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
	credential "github.com/aliyun/credentials-go/credentials"
)

const (
	// userAgentAcuaPrefix is the fixed official segment prefix for this release.
	userAgentAcuaPrefix = "acua/0.5.0"
	// userAgentAcucPrefix is the fixed caller segment prefix for this release.
	userAgentAcucPrefix = "acuc/0.1"
	// userAgentCoreVersion is the openapi core release advertised in "d".
	userAgentCoreVersion = "2.2.7"
	// userAgentGeneration is the SDK generation advertised in "sg".
	userAgentGeneration = "2"
)

// userAgentAgentRules maps an Agent marker environment variable to its code.
// Several markers may match at once; every detected code is reported. The
// table mirrors the aliases and match conditions the CLI uses. Every marker,
// including COPILOT_CLI, is a hit when its value is non-empty after trimming
// whitespace.
var userAgentAgentRules = []struct{ env, code string }{
	{"AUGMENT_AGENT", "a"},
	{"CLAUDECODE", "b"},
	{"CLAUDE_CODE", "b"},
	{"CURSOR_AGENT", "c"},
	{"CODEX_SHELL", "d"},
	{"CODEX_SANDBOX", "d"},
	{"ANTIGRAVITY_AGENT", "e"},
	{"AMP_CURRENT_THREAD_ID", "f"},
	{"DSH_SHELL", "h"},
	{"MAVIS_SESSION_TRANSFER_CLIENT", "i"},
	{"GEMINI_CLI", "j"},
	{"HERMES_AGENT", "k"},
	{"CLINE_ACTIVE", "l"},
	{"KIMI_AGENT_CLIENT_ID", "m"},
	{"ALIBABA_CLOUD_OPEN_AGENT", "n"},
	{"OPENCODE", "o"},
	{"OPENCODE_CLIENT", "o"},
	{"PI_CODING_AGENT", "p"},
	{"QODER_AGENT", "q"},
	{"QODER_CLI", "r"},
	{"QODERCN_CLI", "r"},
	{"QWENPAW_LOG_LEVEL", "s"},
	{"TRAE_BRAND_NAME", "t"},
	{"KIRO_SESSION_ID", "v"},
	{"WORKBUDDY_APP_NAME", "w"},
	{"COPILOT_CLI", "x"},
	{"QWENWORK_BASE_URL", "y"},
	{"QODERWORK_EXECUTION_ENV", "y"},
	{"ZCODE_APP_VERSION", "z"},
}

// userAgentOfficialFields returns the official insights fields this SDK can
// confirm for the current request. `ac` is supplied by the generated entry
// point (n sync, y async, u unknown) and `cp` is derived from the credential
// type the request actually signs with. Callers cannot inject entries.
func userAgentOfficialFields(asyncCall string, credentialType, credentialPath *string) map[string]string {
	if asyncCall == "a" {
		// Go has no asynchronous entry: the sentinel always describes a
		// synchronous call, even for entries whose DSL body is async elsewhere.
		asyncCall = "n"
	}
	if asyncCall == "" {
		asyncCall = "u"
	}
	return map[string]string{
		"l":  userAgentLanguage(),
		"d":  "openapi-core@" + userAgentCoreVersion,
		"sg": userAgentGeneration,
		"a":  userAgentDetectedAgents(),
		"ac": asyncCall,
		"cp": userAgentCredentialPathWithSnapshot(credentialType, credentialPath),
	}
}

// userAgentCredentialPathWithSnapshot prefers the path reported by the
// credential result that signed this request. Credential packages that predate
// the field, and custom providers, only expose the credential type; cp then
// reports that type and never reconstructs a source or action chain from a
// request header or provider name.
var userAgentCredentialPathPattern = regexp.MustCompile(`^(?:[nu]|(?:[pecsxu],o|[pejsciokhxmu]),(?:(?:oi|[atbdyz])|(?:[fwrl],t|v,[tb]|q,a|g,(?:oi|[atbdyz])))(?:,(?:[fwrl],t|v,[tb]|q,a|g,(?:oi|[atbdyz])))*)$`)

func userAgentCredentialPathWithSnapshot(credentialType, credentialPath *string) string {
	if kind := dara.StringValue(credentialType); kind == "anonymous" || kind == "none" {
		return "n"
	}
	if path := dara.StringValue(credentialPath); userAgentCredentialPathPattern.MatchString(path) {
		return path
	}
	return userAgentCredentialPath(credentialType)
}

// userAgentCredentialPath encodes the credential acquisition path as the cp
// token sequence. When no acquisition snapshot is available only the credential
// type is known, so the source is reported as unknown and no action is guessed.
func userAgentCredentialPath(credentialType *string) string {
	switch strings.ToLower(strings.TrimSpace(dara.StringValue(credentialType))) {
	case "":
		return "u"
	case "anonymous", "none":
		return "n"
	case "access_key":
		return "u,a"
	case "sts":
		return "u,t"
	case "bearer":
		return "u,b"
	case "id_token":
		return "u,d"
	case "ecs_ram_role", "instance", "instance_metadata":
		return "i,f,t"
	case "ram_role_arn":
		return "u,r,t"
	case "oidc_role_arn":
		return "u,w,t"
	case "rsa_key_pair":
		return "u,q,a"
	case "credentials_uri", "credential_uri":
		return "h,t"
	case "cloud_sso":
		return "u,l,t"
	case "oauth":
		return "u,v,t"
	default:
		return "u"
	}
}

// userAgentLanguage reports "<language>/<runtime version>", e.g. "Go/1.26.10".
// Some toolchains append a distro suffix to runtime.Version(); only the leading
// version token is reported.
func userAgentLanguage() string {
	version := strings.TrimPrefix(runtime.Version(), "go")
	if i := strings.IndexAny(version, " ("); i >= 0 {
		version = version[:i]
	}
	return "Go/" + version
}

// userAgentDetectedAgents returns every matching specific Agent code sorted
// ascending. When no specific rule hits, a non-empty AGENT selects the generic
// code "g"; otherwise the completed-but-empty result is "u".
func userAgentDetectedAgents() string {
	seen := map[string]bool{}
	for _, rule := range userAgentAgentRules {
		value := strings.TrimSpace(os.Getenv(rule.env))
		if value == "" {
			continue
		}
		seen[rule.code] = true
	}
	if len(seen) == 0 {
		if strings.TrimSpace(os.Getenv("AGENT")) != "" {
			return "g"
		}
		return "u"
	}
	codes := make([]string, 0, len(seen))
	for code := range seen {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	return strings.Join(codes, ",")
}

// userAgentListFields are official keys whose values are comma separated lists.
// Their separating commas are structural and must stay literal, while every
// element is still encoded as text.
var userAgentListFields = map[string]bool{"a": true, "f": true, "cp": true}

// userAgentEnumFields are official keys whose values are single enum codes.
// Text that cannot be represented is reported as the unknown code "u".
var userAgentEnumFields = map[string]bool{"sg": true, "cs": true, "cm": true, "ac": true}

// GetUserAgentValue returns the User-Agent value written to request headers for
// the default entry context.
func GetUserAgentValue(userAgent *string, disableSdkUserAgentInsights *bool) (_result *string) {
	return getUserAgentValue(userAgent, disableSdkUserAgentInsights, "u", nil, nil)
}

func getUserAgentValue(userAgent *string, disableSdkUserAgentInsights *bool, asyncCall string, credentialType, credentialPath *string) (_result *string) {
	if dara.BoolValue(disableSdkUserAgentInsights) {
		return utils.GetUserAgent(userAgent)
	}
	result := dara.StringValue(utils.GetUserAgent(nil))
	if fields := formatUserAgentFields(userAgentOfficialFields(asyncCall, credentialType, credentialPath)); fields != "" {
		result += " " + userAgentAcuaPrefix + " (" + fields + ")"
	}
	if caller := dara.StringValue(userAgent); caller != "" && isValidUserAgentText(caller) {
		result += " " + userAgentAcucPrefix + " (" + encodeUserAgentCaller(caller) + ")"
	}
	return dara.String(result)
}

// applyUserAgent normalizes the merged header map. A valid request-level value
// takes precedence over the configured caller value.
func applyUserAgent(headers map[string]*string, clientUserAgent *string, disableSdkUserAgentInsights *bool, asyncCall string, credentialType, credentialPath *string) {
	disabled := dara.BoolValue(disableSdkUserAgentInsights)
	caller := ""
	for key, value := range headers {
		if strings.EqualFold(key, "user-agent") {
			if value != nil && *value != "" {
				if disabled {
					caller = *value
				} else if isValidUserAgentText(*value) {
					caller = *value
				}
			}
			delete(headers, key)
		}
	}
	if caller == "" && clientUserAgent != nil && *clientUserAgent != "" {
		// The closed-concat path keeps the caller value verbatim, including text
		// the HTTP stack later rejects; the default path validates and falls back.
		if disabled || isValidUserAgentText(*clientUserAgent) {
			caller = *clientUserAgent
		}
	}
	headers["user-agent"] = getUserAgentValue(dara.String(caller), disableSdkUserAgentInsights, asyncCall, credentialType, credentialPath)
}

// credentialType returns the type advertised by a credential object. It is nil
// for anonymous requests so cp falls back to the unknown path.
func credentialType(credential interface{ GetType() *string }) *string {
	if credential == nil {
		return nil
	}
	return credential.GetType()
}

// CredentialModelPath returns the credential path recorded on the credential
// result that signed this request. Credential packages that predate the field,
// and custom models, return nil so cp degrades to the credential type. The
// optional getter keeps the SDK compatible with the released package.
func CredentialModelPath(credentialModel interface{}) *string {
	source, ok := credentialModel.(interface{ GetCredentialPath() *string })
	if !ok {
		return nil
	}
	return source.GetCredentialPath()
}

// credentialSnapshot freezes the credential acquisition made for a request so
// the signing gateway and the User-Agent read the same material. An acquisition
// failure is returned by CredentialSnapshot instead of being carried here, so
// the caller decides to retry or fail before the interceptor chain runs.
type credentialSnapshot struct {
	source credential.Credential
	model  *credential.CredentialModel
}

func (c *credentialSnapshot) GetCredential() (*credential.CredentialModel, error) {
	if c.model != nil {
		return c.model, nil
	}
	return c.source.GetCredential()
}

func (c *credentialSnapshot) GetType() *string {
	if c.model != nil {
		return c.model.Type
	}
	return c.source.GetType()
}

func (c *credentialSnapshot) GetAccessKeyId() (*string, error) {
	if c.model != nil {
		return c.model.AccessKeyId, nil
	}
	return c.source.GetAccessKeyId()
}

func (c *credentialSnapshot) GetAccessKeySecret() (*string, error) {
	if c.model != nil {
		return c.model.AccessKeySecret, nil
	}
	return c.source.GetAccessKeySecret()
}

func (c *credentialSnapshot) GetSecurityToken() (*string, error) {
	if c.model != nil {
		return c.model.SecurityToken, nil
	}
	return c.source.GetSecurityToken()
}

func (c *credentialSnapshot) GetBearerToken() *string {
	if c.model != nil {
		return c.model.BearerToken
	}
	return c.source.GetBearerToken()
}

func (c *credentialSnapshot) GetCredentialPath() *string {
	if c.model == nil {
		return nil
	}
	return CredentialModelPath(c.model)
}

// CredentialSnapshot freezes the credential acquisition used by this request so
// the SPI gateway signs with the same material the User-Agent reports. Anonymous
// requests keep the configured credential untouched and acquire nothing. The
// acquisition error is returned unchanged so the caller can retry by exception
// name or fail before the interceptor chain runs.
func CredentialSnapshot(source credential.Credential, authType *string) (_result credential.Credential, _err error) {
	if source == nil || strings.EqualFold(strings.TrimSpace(dara.StringValue(authType)), "Anonymous") {
		return source, nil
	}
	model, err := source.GetCredential()
	if err != nil {
		return source, err
	}
	return &credentialSnapshot{source: source, model: model}, nil
}

// CredentialSnapshotType returns the credential type of the acquisition result
// that signed the request. A missing snapshot yields nil so cp keeps its
// fallback.
func CredentialSnapshotType(credentialModel interface{}) *string {
	if snapshot, ok := credentialModel.(*credentialSnapshot); ok {
		if snapshot == nil {
			return nil
		}
		return CredentialSnapshotType(snapshot.model)
	}
	if model, ok := credentialModel.(*credential.CredentialModel); ok {
		if model == nil {
			return nil
		}
		return model.Type
	}
	return nil
}

// ApplyUserAgentWithCredential uses the type advertised by a live credential object.
// Without an acquisition snapshot it reports the credential type only.
func ApplyUserAgentWithCredential(headers map[string]*string, clientUserAgent *string, disableSdkUserAgentInsights *bool, asyncCall string, credential interface{ GetType() *string }) {
	applyUserAgent(headers, clientUserAgent, disableSdkUserAgentInsights, asyncCall, credentialType(credential), nil)
}

// credentialTypeForAuthType reports the injected token type or anonymous for
// anonymous requests. Other requests use the type from the signing snapshot.
func credentialTypeForAuthType(headers map[string]*string, authType *string, credentialType *string) *string {
	if !strings.EqualFold(strings.TrimSpace(dara.StringValue(authType)), "Anonymous") {
		return credentialType
	}
	for key, value := range headers {
		if value == nil || *value == "" {
			continue
		}
		switch strings.ToLower(key) {
		case "x-acs-zero-trust-idtoken":
			return dara.String("id_token")
		case "authorization":
			if strings.HasPrefix(strings.ToLower(*value), "bearer ") {
				return dara.String("bearer")
			}
		}
	}
	return dara.String("anonymous")
}

// ApplyUserAgentForAuthTypeWithSnapshot applies the User-Agent using the
// credential type and the optional path reported by the credential result that
// signed this request. An Anonymous entry never reports the configured
// credential: cp comes from the material the caller injected.
func ApplyUserAgentForAuthTypeWithSnapshot(headers map[string]*string, clientUserAgent *string, disableSdkUserAgentInsights *bool, asyncCall *string, authType *string, credentialType, credentialPath *string) {
	resolvedType := credentialTypeForAuthType(headers, authType, credentialType)
	if strings.EqualFold(strings.TrimSpace(dara.StringValue(authType)), "Anonymous") {
		credentialPath = nil
	}
	applyUserAgent(headers, clientUserAgent, disableSdkUserAgentInsights, dara.StringValue(asyncCall), resolvedType, credentialPath)
}

func formatUserAgentFields(fields map[string]string) string {
	keys := make([]string, 0, len(fields))
	for k, v := range fields {
		if k != "" && v != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		encoded, ok := encodeUserAgentOfficialValue(k, fields[k])
		if !ok {
			if userAgentEnumFields[k] {
				encoded = "u"
			} else {
				continue
			}
		}
		pairs = append(pairs, k+"="+encoded)
	}
	return strings.Join(pairs, ";")
}

// encodeUserAgentOfficialValue encodes one official field according to its type.
// List fields keep their structural commas and encode each element as text.
// It reports false when the text cannot be reported, so the caller can fall back
// to the field convention (unknown code or omission).
func encodeUserAgentOfficialValue(key, value string) (string, bool) {
	if userAgentListFields[key] {
		parts := strings.Split(value, ",")
		encoded := make([]string, len(parts))
		for i, part := range parts {
			if !isValidUserAgentText(part) {
				return "", false
			}
			encoded[i] = encodeUserAgentFieldValue(part)
		}
		return strings.Join(encoded, ","), true
	}
	if !isValidUserAgentText(value) {
		return "", false
	}
	return encodeUserAgentFieldValue(value), true
}

// isValidUserAgentText reports whether text can be written into a User-Agent
// segment: it must be valid UTF-8 and must not contain Unicode control
// characters. Anything else is discarded instead of being reported.
func isValidUserAgentText(value string) bool {
	for i := 0; i < len(value); {
		r, size := utf8.DecodeRuneInString(value[i:])
		if r == utf8.RuneError && size == 1 {
			return false
		}
		if unicode.IsControl(r) {
			return false
		}
		i += size
	}
	return true
}

// encodeUserAgentCaller escapes caller supplied text for the acuc block: only the
// percent sign, parentheses and backslash are escaped, other printable ASCII is
// kept literally, and non-printable or non-ASCII characters are percent-encoded
// per UTF-8 byte exactly once from the original characters.
func encodeUserAgentCaller(value string) string {
	var b strings.Builder
	for _, r := range value {
		switch r {
		case '%':
			b.WriteString("%25")
		case '(':
			b.WriteString("%28")
		case ')':
			b.WriteString("%29")
		case '\\':
			b.WriteString("%5C")
		default:
			if r >= 0x20 && r <= 0x7e {
				b.WriteRune(r)
				continue
			}
			for _, by := range []byte(string(r)) {
				writePercentByte(&b, by)
			}
		}
	}
	return b.String()
}

// encodeUserAgentFieldValue escapes an official field value: ASCII letters,
// digits and ._~:/+@- stay literal, every other UTF-8 byte becomes uppercase %HH.
func encodeUserAgentFieldValue(value string) string {
	var b strings.Builder
	for _, by := range []byte(value) {
		if isUserAgentFieldLiteral(by) {
			b.WriteByte(by)
			continue
		}
		writePercentByte(&b, by)
	}
	return b.String()
}

func isUserAgentFieldLiteral(c byte) bool {
	if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
		return true
	}
	switch c {
	case '.', '_', '~', ':', '/', '+', '@', '-':
		return true
	}
	return false
}

func writePercentByte(b *strings.Builder, c byte) {
	const hexDigits = "0123456789ABCDEF"
	b.WriteByte('%')
	b.WriteByte(hexDigits[c>>4])
	b.WriteByte(hexDigits[c&0x0f])
}
