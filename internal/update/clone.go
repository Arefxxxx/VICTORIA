package update

// Clone prevents callers from changing manager-owned slices or rollback data.
func (s Snapshot) Clone() Snapshot {
	result := s
	if s.Releases != nil {
		result.Releases = make([]ReleaseSummary, len(s.Releases))
		for index, release := range s.Releases {
			result.Releases[index] = release
			result.Releases[index].SupportedPlatforms = append([]Platform(nil), release.SupportedPlatforms...)
		}
	}
	result.History = cloneHistory(s.History)
	return result
}

func cloneHistory(entries []HistoryEntry) []HistoryEntry {
	if entries == nil {
		return nil
	}
	result := make([]HistoryEntry, len(entries))
	copy(result, entries)
	for index := range result {
		if entries[index].Rollback != nil {
			rollback := *entries[index].Rollback
			result[index].Rollback = &rollback
		}
	}
	return result
}

func cloneRelease(release Release) Release {
	result := release
	result.SupportedPlatforms = append([]Platform(nil), release.SupportedPlatforms...)
	result.Packages = append([]Package(nil), release.Packages...)
	if release.Rollback != nil {
		rollback := *release.Rollback
		result.Rollback = &rollback
	}
	return result
}

func cloneReleases(releases []Release) []Release {
	if releases == nil {
		return nil
	}
	result := make([]Release, len(releases))
	for index, release := range releases {
		result[index] = cloneRelease(release)
	}
	return result
}

func releaseSummaries(releases []Release) []ReleaseSummary {
	if releases == nil {
		return nil
	}
	result := make([]ReleaseSummary, 0, len(releases))
	for _, release := range releases {
		result = append(result, ReleaseSummary{
			Version:                 release.Version,
			ReleaseDate:             release.ReleaseDate,
			Kind:                    release.Kind,
			Changelog:               release.Changelog,
			SupportedPlatforms:      append([]Platform(nil), release.SupportedPlatforms...),
			MinimumSupportedVersion: release.Compatibility.MinimumSupportedVersion,
		})
	}
	return result
}
