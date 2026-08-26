package model

func CloneRooms(source map[string]RoomSnapshot) map[string]RoomSnapshot {
	result := make(map[string]RoomSnapshot, len(source))
	for key, room := range source {
		result[key] = room
	}
	return result
}

func CloneZone(source ZoneSnapshot) ZoneSnapshot {
	result := source
	result.Rooms = CloneRooms(source.Rooms)
	return result
}

func CloneZones(source map[string]ZoneSnapshot) map[string]ZoneSnapshot {
	result := make(map[string]ZoneSnapshot, len(source))
	for key, zone := range source {
		result[key] = CloneZone(zone)
	}
	return result
}

func CloneStrings(source []string) []string {
	if source == nil {
		return nil
	}
	result := make([]string, len(source))
	copy(result, source)
	return result
}

func ClonePermit(source PermitDecision) PermitDecision {
	result := source
	result.Prerequisites = CloneStrings(source.Prerequisites)
	result.Failed = CloneStrings(source.Failed)
	return result
}

func CloneOperations(source []OperationRecord) []OperationRecord {
	result := make([]OperationRecord, len(source))
	copy(result, source)
	return result
}

func CloneEquipment(source []EquipmentStatus) []EquipmentStatus {
	result := make([]EquipmentStatus, len(source))
	copy(result, source)
	return result
}

func CloneInterlocks(source []InterlockStatus) []InterlockStatus {
	result := make([]InterlockStatus, len(source))
	copy(result, source)
	return result
}

func CloneIncidents(source []Incident) []Incident {
	result := make([]Incident, len(source))
	copy(result, source)
	return result
}

func CloneSamples(source []SensorSample) []SensorSample {
	result := make([]SensorSample, len(source))
	copy(result, source)
	return result
}
