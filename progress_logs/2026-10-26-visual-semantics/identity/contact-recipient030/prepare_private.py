"""Adapt the retained typed publisher in an isolated source tree only."""
import argparse
from pathlib import Path


def replace_once(text, old, new):
    assert text.count(old) == 1, old[:100]
    return text.replace(old, new)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("templates", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    args.output.mkdir(exist_ok=False)
    fixture = (args.templates / "private_fixture.go.tmpl").read_text()
    scope = (args.templates / "private_scope_v2.go.tmpl").read_text()
    tests = (args.templates / "private_fixture_test_v2.go.tmpl").read_text()

    def rename(text):
        for old, new in [
            ("remoteCompactLight", "contactCompact"),
            ("RemoteCompactLight", "ContactCompact"),
            ("remote-light006", "contact030"),
            ("172.30.236.", "172.30.254."),
            ("ExpectedLight", "ExpectedValue"),
            ("OriginalLight", "OriginalValue"),
            ("LastLight", "LastValue"),
            ("request.Light", "request.Value"),
            ("r.Light", "r.Value"),
            ("FriendSlots", "SessionMemberSlots"),
        ]:
            text = text.replace(old, new)
        return text

    fixture, scope, tests = map(rename, (fixture, scope, tests))
    fixture = fixture.replace('`json:"expected_light"`', '`json:"expected_value"`')
    fixture = replace_once(fixture, 'Light             *int32 `json:"light,omitempty"`',
                           'Value             *int32 `json:"value,omitempty"`\n\tField string `json:"field"`')
    fixture = fixture.replace('"c3faedefcc58f0a0f5ae0cef5f372ff08af4d67a7598bc02b76adf0d3bbd1659"',
                              '"db36fb7595c74ac16a15fa7f941e71a8544e831e63f6d59182ec913acf001e2b"')
    fixture = replace_once(fixture, 'func contactCompactValue(body []byte) (int32, error) {',
                           '''func contactCompactValue(body []byte, field string) (int32, error) {
	index := 1
	if field == "level" { index = 0 } else if field != "light" { return 0, fmt.Errorf("unsupported compact display field") }
''')
    fixture = fixture.replace('spans[3].Children[1]', 'spans[3].Children[index]')
    fixture = fixture.replace('contactCompactValue(body)', 'contactCompactValue(body, request.Field)')
    fixture = replace_once(fixture, 'request.ExpectedValue == nil {',
                           'request.ExpectedValue == nil || (request.Field != "light" && request.Field != "level") {')
    fixture = replace_once(fixture, 'len(fixture.Baselines) != 0 || request.Value != nil || *request.ExpectedValue != 8',
                           'len(fixture.Baselines) >= 2 || fixture.Baselines[request.BaselineID] != nil || request.Value != nil || *request.ExpectedValue != contactCompactOriginal(request.Field)')
    fixture = fixture.replace('err != nil || original != 8', 'err != nil || original != contactCompactOriginal(request.Field)')
    fixture = replace_once(fixture, 'request.AccountKey != baseline.Request.AccountKey ||',
                           'request.Field != baseline.Request.Field || request.AccountKey != baseline.Request.AccountKey ||')
    fixture = replace_once(fixture, 'request.Value == nil || *request.Value != 8 && *request.Value != 42',
                           'request.Value == nil || !contactCompactLegal(request.Field, *request.Value)')
    fixture = replace_once(fixture,
                           '(bapwire.CompactCharacterActivity{Display: &bapwire.CharacterLevelDisplay{Light: &attempt.Desired}}).Marshal()',
                           'contactCompactDelta(baseline.Request.Field, attempt.Desired)')
    fixture += '''
func contactCompactOriginal(field string) int32 {
	if field == "level" { return 2 }
	return 8
}

func contactCompactLegal(field string, value int32) bool {
	if field == "level" { return value == 2 || value == 17 }
	return field == "light" && (value == 8 || value == 42)
}

func contactCompactDelta(field string, value int32) ([]byte, error) {
	display := &bapwire.CharacterLevelDisplay{}
	switch field {
	case "level": display.Level = &value
	case "light": display.Light = &value
	default: return nil, fmt.Errorf("unsupported compact display field")
	}
	return (bapwire.CompactCharacterActivity{Display: display}).Marshal()
}
'''
    # The full prior Tower lifetime, admission, slot, Ready/Started, source-cache,
    # subscription and final-writer guards remain. Only the namespace changes.
    tests = replace_once(tests, 'func contactCompactTestFixture(t *testing.T)',
                         'func contactCompactTestFixture(t *testing.T, fields ...string)')
    tests = replace_once(tests, '\tt.Helper()\n\tdata, err :=',
                         '\tt.Helper()\n\tfield := "light"\n\tif len(fields) == 1 { field = fields[0] }\n\tdata, err :=')
    tests = replace_once(tests, '\texpected := int32(8)',
                         '\tp.Field = field\n\texpected := contactCompactOriginal(field)')
    tests = replace_once(tests, 'func TestContactCompactEncryptedRoundTrip(t *testing.T) {',
                         '''func TestContactCompactEncryptedRoundTrip(t *testing.T) {
	for _, field := range []string{"light", "level"} {
		t.Run(field, func(t *testing.T) { contactCompactEncryptedRoundTrip(t, field) })
	}
}

func contactCompactEncryptedRoundTrip(t *testing.T, field string) {''')
    start = tests.index('func contactCompactEncryptedRoundTrip')
    end = tests.index('\nfunc ', start + 10)
    body = tests[start:end]
    body = body.replace('contactCompactTestFixture(t)', 'contactCompactTestFixture(t, field)', 1)
    body = body.replace('last := int32(8)', 'last := contactCompactOriginal(field)\n\ttreatment := int32(42)\n\tif field == "level" { treatment = 17 }')
    body = body.replace('{{"A", 8}, {"B", 42}, {"A2", 8}, {"original-cleanup", 8}}',
                        '{{"A", last}, {"B", treatment}, {"A2", last}, {"original-cleanup", last}}')
    body = body.replace('contactCompactValue(child.Body)', 'contactCompactValue(child.Body, field)')
    body = body.replace('step.value == 8', 'step.value == baseline.OriginalValue')
    body = body.replace('(bapwire.CompactCharacterActivity{Display: &bapwire.CharacterLevelDisplay{Light: &baseline.OriginalValue}}).Marshal()',
                        'contactCompactDelta(field, baseline.OriginalValue)')
    body = body.replace('stage=%s value=%d payload_hex=%x full_body_hex=%x", step.name,',
                        'field=%s stage=%s value=%d payload_hex=%x full_body_hex=%x", field, step.name,')
    tests = tests[:start] + body + tests[end:]
    for filename, text in [('contact_fixture.go.tmpl', fixture),
                           ('contact_scope.go.tmpl', scope),
                           ('contact_fixture_test.go.tmpl', tests)]:
        (args.output / filename).write_text(text)


if __name__ == "__main__":
    main()
