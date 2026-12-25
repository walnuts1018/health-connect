package google

import "testing"

func TestDecodeTCXPreservesTrackBoundariesAndMissingPosition(t *testing.T) {
	activities, err := DecodeTCX([]byte(`<TrainingCenterDatabase xmlns:ns="http://www.garmin.com/xmlschemas/ActivityExtension/v2"><Activities><Activity Sport="Running"><Lap StartTime="2026-01-01T00:00:00Z"><Track><Trackpoint><Time>2026-01-01T00:00:01.123456789Z</Time><Position><LatitudeDegrees>0</LatitudeDegrees><LongitudeDegrees>1.234567891</LongitudeDegrees></Position></Trackpoint></Track><Track><Trackpoint><Extensions><ns:TPX><ns:Speed>0</ns:Speed></ns:TPX></Extensions></Trackpoint></Track></Lap></Activity></Activities></TrainingCenterDatabase>`))
	if err != nil {
		t.Fatal(err)
	}
	tracks := activities[0].Laps[0].Tracks
	if len(tracks) != 2 {
		t.Fatalf("got %d tracks", len(tracks))
	}
	first, second := tracks[0].Points[0], tracks[1].Points[0]
	if first.Latitude == nil || !first.Latitude.IsZero() || first.Longitude == nil || first.Longitude.String() != "1.234567891" || first.Time.Nanosecond() != 123456789 {
		t.Fatal("coordinates or time lost")
	}
	if second.Latitude != nil || second.Speed == nil || !second.Speed.IsZero() {
		t.Fatal("missing position or explicit zero lost")
	}
}
