package updates

import (
	"encoding/json"
	"testing"
)

// listed is GitHub's list of releases with these tags, each with a manifest.
func listed(t *testing.T, tags ...string) []byte {
	t.Helper()
	list := []map[string]any{}
	for _, tag := range tags {
		list = append(list, map[string]any{"tag_name": tag, "assets": []map[string]any{
			{"name": "wayfare.zip", "browser_download_url": "zip of " + tag},
			{"name": Manifest, "browser_download_url": tag},
		}})
	}
	data, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestNewestComparesTheVersions(t *testing.T) {
	for name, c := range map[string]struct {
		tags []string
		want string
	}{
		"a beta after a release":          {[]string{"v1.1.0-beta.1", "v1.0.0"}, "v1.1.0-beta.1"},
		"a release after its betas":       {[]string{"v1.1.0", "v1.1.0-beta.2"}, "v1.1.0"},
		"a fix of an older version":       {[]string{"v1.0.1", "v1.1.0-beta.1"}, "v1.1.0-beta.1"},
		"betas counted as numbers":        {[]string{"v1.1.0-beta.9", "v1.1.0-beta.10"}, "v1.1.0-beta.10"},
		"versions counted as numbers":     {[]string{"v1.9.0", "v1.10.0"}, "v1.10.0"},
		"no other suffix":                 {[]string{"v2.0.0-alpha.1", "v2.0.0-rc.1", "v2.0.0-beta", "nightly", "v1.0.0"}, "v1.0.0"},
		"a number too large to be read":   {[]string{"v99999999999999999999.0.0", "v1.0.0"}, "v1.0.0"},
		"no releases that can be offered": {[]string{"v2.0.0-alpha.1"}, ""},
		"no releases":                     {nil, ""},
	} {
		if got, err := Newest(listed(t, c.tags...)); got != c.want || err != nil {
			t.Errorf("%s: got %q, %v, want %q", name, got, err, c.want)
		}
	}
}

func TestNewestLeavesOutWhatCannotBeInstalled(t *testing.T) {
	list := []byte(`[
		{"tag_name": "v1.3.0", "draft": true, "assets": [{"name": "update.json", "browser_download_url": "draft"}]},
		{"tag_name": "v1.2.0", "assets": [{"name": "wayfare.zip", "browser_download_url": "zip"}]},
		{"tag_name": "v1.1.0", "assets": [{"name": "update.json", "browser_download_url": "right"}]}
	]`)
	if got, err := Newest(list); got != "right" || err != nil {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestNewestRefusesWhatIsNotAList(t *testing.T) {
	if got, err := Newest([]byte(`{"message": "Not Found"}`)); err == nil {
		t.Errorf("got %q and no error", got)
	}
}
