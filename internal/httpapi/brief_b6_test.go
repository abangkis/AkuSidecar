package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestBriefB6OfflineChrome(t *testing.T) {
	chrome := os.Getenv("AKU_OFFLINE_CHROME")
	if chrome == "" {
		t.Skip("set AKU_OFFLINE_CHROME for the isolated UI comparison")
	}
	f := newHTTPTimelineFixture(t)
	f.ready(t)
	settings, err := f.s.store.GetSettings(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	settings.TimelineCapacity = 10
	if err := f.s.store.SaveSettings(t.Context(), settings); err != nil {
		t.Fatal(err)
	}
	f.visible(t, 6)
	text := "Stone Maps brings a new offline atlas to the watch app for walkers. The watch can store six regions. Downloads require a phone on Wi-Fi. The maps include contour lines and labels for paths maintained by local walking clubs."
	f.exec(t, `UPDATE timeline_items SET
		evidence_snapshot_json=json_object('evidenceKey',evidence_key,'author','Stone Maps','text',?),
		item_json=json_object('evidenceKey',evidence_key,'author','Stone Maps','whatChanged','Stone Maps brings an offline atlas to the watch app for walkers.','evidenceState','primary'),
		assessment_json=json_object('contentType','release')`, text)
	f.exec(t, `UPDATE timeline_items SET
		evidence_snapshot_json=json_object('evidenceKey',evidence_key,'author','Kebun Alam','text',?),
		item_json=json_object('evidenceKey',evidence_key,'author','Kebun Alam','whatChanged','A study of planting methods.','evidenceState','primary'),
		assessment_json=json_object('contentType','research') WHERE id='item-01'`,
		"Tim kami membandingkan dua cara menanam selada di kebun percobaan selama musim hujan. Bedeng tinggi unggul. Selisih hasil panen hanya terlihat di lahan dengan tanah liat. Catatan pengamatan harian tersedia di kantor kebun.")
	f.exec(t, `UPDATE timeline_items SET
		evidence_snapshot_json=json_object('evidenceKey',evidence_key,'author','Northgate Lab','text',?),
		item_json=json_object('evidenceKey',evidence_key,'author','Northgate Lab','whatChanged','Navigation accuracy improved in the field study. The effect appeared only on routes with separate cycle lanes.','evidenceState','secondary'),
		assessment_json=json_object('contentType','research') WHERE id='item-02'`,
		strings.Repeat("The background notes document the history of the local cycling group and the changes to its routes. ", 4)+
			"Our field study compared two styles of signage for cyclists at busy intersections. Navigation accuracy improved. The effect appeared only on routes with separate cycle lanes.\nKey <sample> & end.")
	f.exec(t, `UPDATE timeline_items SET
		evidence_snapshot_json=json_object('evidenceKey',evidence_key,'author','Maya','text',?),
		item_json=json_object('evidenceKey',evidence_key,'author','Maya','whatChanged','Pengalaman saya bekerja di ruang baca dekat rumah selama liburan sekolah mengubah kebiasaan pagi saya.','evidenceState','primary'),
		assessment_json=json_object('contentType','story') WHERE id='item-03'`,
		"Pengalaman saya bekerja di ruang baca dekat rumah selama liburan sekolah mengubah kebiasaan pagi saya. Saya lebih mudah berkonsentrasi. Manfaat itu hanya terasa ketika telepon saya matikan. Sepulang kerja saya biasanya singgah di warung dekat halte bus.")
	f.exec(t, `UPDATE timeline_items SET
		evidence_snapshot_json=json_object('evidenceKey',evidence_key,'author','Ruang Baca','text',?),
		item_json=json_object('evidenceKey',evidence_key,'author','Ruang Baca','whatChanged','Biaya dan ketentuan pelatihan fasilitator perpustakaan kampung.','evidenceState','primary'),
		assessment_json=json_object('contentType','announcement') WHERE id='item-04'`,
		"Pendaftaran pelatihan fasilitator untuk penggerak perpustakaan kampung dibuka mulai pekan ini di aula kota. Biaya penginapan ditanggung panitia. Penggantian hanya tersedia bagi peserta dari luar provinsi. Brosur program tersedia di balai desa dan di ruang baca.")
	f.exec(t, `UPDATE timeline_items SET
		evidence_snapshot_json=json_object('evidenceKey',evidence_key,'author','South Library','text',?),
		item_json=json_object('evidenceKey',evidence_key,'author','South Library','whatChanged','The community library tested a new system for volunteers shelving donated books. The collection has a permanent home in the north wing.','evidenceState','primary'),
		assessment_json=json_object('contentType','other') WHERE id='item-05'`,
		"The community library tested a new system for volunteers shelving donated books. The schedule was printed on recycled paper. The collection has a permanent home in the north wing. The library is next to the town square and a cafe.")
	handler := f.s.http.Handler
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/analysis") || strings.HasSuffix(r.URL.Path, "/evaluate") || strings.HasSuffix(r.URL.Path, "/brief-topics") {
			t.Errorf("unexpected request %s", r.URL.Path)
			http.Error(w, "not allowed", 403)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	defer site.Close()
	runOfflineUIFixture(t, chrome, "brief-b6-ui-fixture.mjs", os.Getenv("AKU_BRIEF_ARTIFACTS"), site.URL)
	s, err := f.s.store.GetSettings(t.Context())
	if err != nil || s.DefaultPresentation != "source" {
		t.Fatal("layout was not restored", err)
	}
	if f.count(t, "SELECT COUNT(*) FROM reasoning_invocations") != 0 || f.count(t, "SELECT COUNT(*) FROM memory_items") != 0 ||
		f.count(t, "SELECT COUNT(*) FROM timeline_items WHERE json_type(item_json,'$.briefHint') IS NOT NULL") != 0 ||
		f.count(t, "SELECT COUNT(*) FROM timeline_items WHERE json_extract(item_json,'$.evidenceState')='primary'") != 5 ||
		f.count(t, "SELECT COUNT(*) FROM timeline_items WHERE json_extract(item_json,'$.evidenceState')='secondary'") != 1 {
		t.Fatal("read or settings change triggered inference, a save, or a rewrite")
	}
}
