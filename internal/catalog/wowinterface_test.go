package catalog

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func withWoWInterfaceTestEndpoint(t *testing.T, server *httptest.Server) {
	t.Helper()
	old := WoWInterfaceEndpoint
	WoWInterfaceEndpoint = server.URL
	t.Cleanup(func() { WoWInterfaceEndpoint = old })
}

func TestSearchWoWInterface(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/downloads/search.php" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("search") != "ElvUI" {
			t.Errorf("search = %q", r.URL.Query().Get("search"))
		}
		_, _ = fmt.Fprint(w, `<html><body><table>
			<tr>
				<td class="alt2" align="center" nowrap><div class="searchcaticon"></div></td>
				<td class="alt2" align="left"><a href="fileinfo.php?s=abc&amp;id=25941">ElvUI Login Screen</a></td>
				<td class="alt2" align="center"><a href="/forums/member.php?userid=1">Eltreum</a></td>
				<td class="alt2" align="center"><a href="index.php?cid=1">Graphical Compilations</a></td>
				<td class="alt2" align="center">59,530</td>
				<td class="alt2" align="center">11-23-26</td>
			</tr>
		</table></body></html>`)
	}))
	defer server.Close()
	withWoWInterfaceTestEndpoint(t, server)

	results, err := SearchWoWInterface(context.Background(), "ElvUI")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("results = %+v", results)
	}
	result := results[0]
	if result.Source != SourceWoWInterface || result.Slug != "25941" || result.ID != 25941 {
		t.Errorf("result = %+v", result)
	}
	if result.Name != "ElvUI Login Screen" || result.Author != "Eltreum" ||
		result.Summary != "Graphical Compilations" || result.Downloads != 59530 {
		t.Errorf("result = %+v", result)
	}
}

func TestGetWoWInterfaceProject(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/downloads/info25941.html" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `<html><head>
			<meta property="og:image" content="//cdn-wow.mmoui.com/preview/pvw76369.png"/>
		</head><body>
			<div id="patch"><abbr title="Compatible">12.0.7</abbr></div>
			<h1>ElvUI Login Screen&nbsp; </h1>
			<div id="author"><div id="version">Version: 3.2.4</div>by: <a href="/forums/member.php?userid=1"><b>Eltreum</b></a></div>
			<div class="postmessage"><p>Changes the <b>login</b> screen.</p></div>
			<div class="fileinfo-pics">
				<a href="//cdn-wow.mmoui.com/preview/pvw76369.png" class="lightbox" rel="filepics" title="Login Screen"><img src="//cdn-wow.mmoui.com/preview/pvw76369_thumb.png"/></a>
			</div>
			<table>
				<tr><td class="alt2 titletext">Downloads:</td><td class="alt2">59,530</td></tr>
				<tr><td class="alt1 titletext">Compatibility:</td><td class="alt1"><div>Midnight Patch (12.0.7)</div><div>Classic (1.15.9)</div><div>WoW Forever (1.60.1)</div></td></tr>
			</table>
			<div id="size">(21MB)</div>
			<div id="safe">Updated: 11-23-26 01:25 PM</div>
			<div class="boxtab-section-hide" id="changelog_t"><div class="postmessage">Updated forever glues.</div></div>
		</body></html>`)
	}))
	defer server.Close()
	withWoWInterfaceTestEndpoint(t, server)

	project, err := GetWoWInterfaceProject(context.Background(), "25941")
	if err != nil {
		t.Fatal(err)
	}
	if project.Name != "ElvUI Login Screen" || project.Version != "3.2.4" || project.Author != "Eltreum" {
		t.Errorf("project = %+v", project)
	}
	if project.Patch != "12.0.7" {
		t.Errorf("patch = %q", project.Patch)
	}
	if project.Description != "Changes the login screen." {
		t.Errorf("description = %q", project.Description)
	}
	if project.Changelog != "Updated forever glues." {
		t.Errorf("changelog = %q", project.Changelog)
	}
	if project.Downloads != 59530 || project.Size != 21<<20 {
		t.Errorf("downloads/size = %d/%d", project.Downloads, project.Size)
	}
	if project.Updated != "11-23-26 01:25 PM" {
		t.Errorf("updated = %q", project.Updated)
	}
	if !project.SupportsGameVersion("12.0.7") || !project.SupportsGameVersion("1.15.9") {
		t.Errorf("compatibility = %v", project.Compatibility)
	}
	if project.SupportsGameVersion("2.5.6") {
		t.Fatalf("unlisted game version should not be supported (compat=%v versions=%v)", project.Compatibility, project.Versions)
	}
	if len(project.Screenshots) != 1 || !strings.HasPrefix(project.Screenshots[0].URL, "https://cdn-wow.mmoui.com/preview/") {
		t.Errorf("screenshots = %+v", project.Screenshots)
	}
}

func TestWoWInterfaceDownloadURL(t *testing.T) {
	var landingPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		landingPath = r.URL.RequestURI()
		if r.URL.Path != "/downloads/landing.php" || r.URL.Query().Get("fileid") != "25941" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `<html><body>
			<a href="https://cdn.wowinterface.com/downloads/file25941/1795461954-elvui.zip">Download</a>
		</body></html>`)
	}))
	defer server.Close()
	withWoWInterfaceTestEndpoint(t, server)

	downloadURL, err := WoWInterfaceDownloadURL(context.Background(), "25941")
	if err != nil {
		t.Fatal(err)
	}
	if downloadURL != "https://cdn.wowinterface.com/downloads/file25941/1795461954-elvui.zip" {
		t.Errorf("downloadURL = %q", downloadURL)
	}
	if landingPath != "/downloads/landing.php?fileid=25941" {
		t.Errorf("landing path = %q", landingPath)
	}
}
