package translate

// profile moves a ChargingProfileType to a ChargingProfile (section 7.8) with
// the name.
func (s source) profile(target fields, name16 string) {
	profile, given := s.object("chargingProfile")
	if !given {
		return
	}

	const (
		kind     = "chargingProfileKind"
		schedule = "chargingSchedule"
	)

	moved := fields{}

	profile.need("chargingProfilePurpose", kind, schedule)
	profile.rename(moved, "id", "chargingProfileId")
	profile.integer(moved, "transactionId")
	profile.purpose(moved)
	// ChargingProfileKindType (section 7.9).
	profile.choose(moved, kind, kind,
		equal("Absolute", "Recurring", "Relative"))
	profile.keep(moved,
		"stackLevel", "recurrencyKind", "validFrom", "validTo")

	schedules := profile.list(schedule)
	if len(schedules) == oneItem {
		moved[schedule] = schedules[firstItem].schedule()
	} else {
		profile.fail(schedule, errOneItem)
	}

	profile.done()

	target[name16] = moved
}

// purpose moves a ChargingProfilePurposeEnumType to a
// ChargingProfilePurposeType (section 7.10).
func (s source) purpose(target fields) {
	const name = "chargingProfilePurpose"

	values := equal("TxDefaultProfile", "TxProfile")
	values["ChargingStationMaxProfile"] = "ChargePointMaxProfile"

	s.choose(target, name, name, values)
}

// schedule returns the ChargingSchedule (section 7.13) of a
// ChargingScheduleType. It has no id, so the id is not sent.
func (s source) schedule() fields {
	const list = "chargingSchedulePeriod"

	moved := fields{}

	s.need("chargingRateUnit", list)
	s.omit("id")
	s.keep(moved, "duration", "startSchedule", "chargingRateUnit",
		"minChargingRate")

	items := s.list(list)
	periods := make([]fields, len(items))

	// ChargingSchedulePeriod (section 7.14).
	for index, period := range items {
		item := fields{}

		period.need("limit")
		period.keep(item, "startPeriod", "limit", "numberPhases")
		period.done()

		periods[index] = item
	}

	moved[list] = periods

	s.done()

	return moved
}
