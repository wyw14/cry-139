package lehr

import "github.com/wyw14/cry-139/internal/ribbon"

func SpeedProof(state ribbon.RibbonState, ack FanAck) ribbon.SpeedProof {
	return ribbon.SpeedProof{Epoch: ack.Epoch, Stable: ack.Stable && ack.Epoch == state.CurrentEpoch}
}

func Permit(profile Profile, values []float64) bool {
	return profile.Valid() && StableTemperature(profile, values)
}

func FanReady(controller *FanController, ack FanAck) bool {
	return controller.AcceptAck(ack)
}
