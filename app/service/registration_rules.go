package service

import (
	"time"

	"eventhub/app/model"
	"eventhub/helper"
)

// hasAvailableQuota memeriksa apakah masih ada kuota tersisa pada event.
func hasAvailableQuota(approvedCount, quota int) bool {
	return approvedCount < quota
}

// canRegisterEvent memvalidasi apakah event masih aktif dan belum berakhir untuk didaftari.
func canRegisterEvent(event *model.Event, now time.Time) error {
	if !event.IsActive {
		return helper.Conflict("event tidak aktif")
	}
	if !event.EndTime.IsZero() && now.After(event.EndTime) {
		return helper.Conflict("event sudah berakhir")
	}
	return nil
}

// canTransitionByPanitia memeriksa apakah panitia boleh mengubah status pendaftaran
// (hanya dari pending ke approved atau rejected).
func canTransitionByPanitia(currentStatus, targetStatus string) bool {
	if currentStatus != model.StatusPending {
		return false
	}
	return targetStatus == model.StatusApproved || targetStatus == model.StatusRejected
}

// validateCancelByParticipant memvalidasi aturan pembatalan pendaftaran oleh peserta:
// - pending -> cancelled: selalu boleh
// - approved -> cancelled: hanya boleh selama event belum dimulai
func validateCancelByParticipant(currentStatus string, eventStart, now time.Time) error {
	switch currentStatus {
	case model.StatusPending:
		return nil
	case model.StatusApproved:
		if !now.Before(eventStart) {
			return helper.Conflict("pendaftaran tidak dapat dibatalkan karena event sudah dimulai")
		}
		return nil
	default:
		return helper.Conflict("pendaftaran tidak dapat dibatalkan pada status saat ini")
	}
}
