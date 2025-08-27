package e2e

import (
	"lunar_rockets/internal"
	"testing"
	"time"
)

func TestMain(m *testing.M) {

	go func() {
		service := &internal.Service{}
		service.Start()
	}()

	time.Sleep(2 * time.Second)
	m.Run()
}

func TestProcessDuplicateMessage(t *testing.T) {
	s := NewMessageTestStage(t)

	// Given
	s.ATestRocket()
	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(1),
		WithRocketInitialSpeed(500),
		WithRocketType("Falcon-9"),
		WithRocketMission("ARTEMIS"),
		WithMessageType("RocketLaunched"),
		WithTimeSent(time.Now().UTC()))

	s.NoError()

	// When
	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(1),
		WithRocketInitialSpeed(500),
		WithRocketType("Falcon-9"),
		WithRocketMission("ARTEMIS"),
		WithMessageType("RocketLaunched"),
		WithTimeSent(time.Now().UTC()))

	// Then
	s.HTTPStatusCodeIs(409)

}

func TestProcessRocketLaunchedMessage(t *testing.T) {

	s := NewMessageTestStage(t)

	// Given
	s.ATestRocket()
	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(1),
		WithRocketInitialSpeed(500),
		WithRocketType("Falcon-9"),
		WithRocketMission("ARTEMIS"),
		WithMessageType("RocketLaunched"),
		WithTimeSent(time.Now().UTC()))

	s.NoError()

	// When
	s.SomeTimePasses(2 * time.Second)

	// Then
	s.ASnapshotIsAvailable(WithRocketAggregateID(s.testRocketID),
		WithRocketAggregateSpeed(500),
		WithRocketAggregateType("Falcon-9"),
		WithRocketAggregateMission("ARTEMIS"),
		WithRocketAggregateSecuenceNumber(1))

	s.NoError()
}

func TestProcessRocketSpeedIncreasedMessage(t *testing.T) {

	s := NewMessageTestStage(t)

	// Given
	s.ATestRocket()
	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(1),
		WithRocketInitialSpeed(500),
		WithRocketType("Falcon-9"),
		WithRocketMission("ARTEMIS"),
		WithMessageType("RocketLaunched"),
		WithTimeSent(time.Now().UTC()))

	s.NoError()

	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(2),
		WithRocketSpeedIncreasedBy(200),
		WithMessageType("RocketSpeedIncreased"),
		WithTimeSent(time.Now().UTC()))

	s.NoError()

	// When
	s.SomeTimePasses(2 * time.Second)

	// Then
	s.ASnapshotIsAvailable(WithRocketAggregateID(s.testRocketID),
		WithRocketAggregateSpeed(700),
		WithRocketAggregateSecuenceNumber(2),
		WithRocketAggregateType("Falcon-9"),
		WithRocketAggregateMission("ARTEMIS"),
		WithRocketAggregateExplodedReason(""))

	s.NoError()
}

func TestProcessRocketSpeedDecreasedMessage(t *testing.T) {

	s := NewMessageTestStage(t)

	// Given
	s.ATestRocket()
	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(1),
		WithRocketInitialSpeed(500),
		WithRocketType("Falcon-9"),
		WithRocketMission("ARTEMIS"),
		WithMessageType("RocketLaunched"),
		WithTimeSent(time.Now().UTC()))

	s.NoError()

	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(2),
		WithRocketSpeedDecreasedBy(200),
		WithMessageType("RocketSpeedDecreased"),
		WithTimeSent(time.Now().UTC()))

	s.NoError()

	// When
	s.SomeTimePasses(2 * time.Second)

	// Then
	s.ASnapshotIsAvailable(WithRocketAggregateID(s.testRocketID),
		WithRocketAggregateSpeed(300),
		WithRocketAggregateSecuenceNumber(2),
		WithRocketAggregateType("Falcon-9"),
		WithRocketAggregateMission("ARTEMIS"),
		WithRocketAggregateExplodedReason(""))

	s.NoError()
}

func TestProcessRocketMissionChangedMessage(t *testing.T) {

	s := NewMessageTestStage(t)

	// Given
	s.ATestRocket()
	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(1),
		WithRocketInitialSpeed(500),
		WithRocketType("Falcon-9"),
		WithRocketMission("ARTEMIS"),
		WithMessageType("RocketLaunched"),
		WithTimeSent(time.Now().UTC()))

	s.NoError()

	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(2),
		WithRocketMissionChangedTo("LUNAR-X"),
		WithMessageType("RocketMissionChanged"),
		WithTimeSent(time.Now().UTC()))

	s.NoError()

	// When
	s.SomeTimePasses(2 * time.Second)

	// Then
	s.ASnapshotIsAvailable(WithRocketAggregateID(s.testRocketID),
		WithRocketAggregateSpeed(500),
		WithRocketAggregateType("Falcon-9"),
		WithRocketAggregateMission("LUNAR-X"),
		WithRocketAggregateExplodedReason(""),
		WithRocketAggregateSecuenceNumber(2))

	s.NoError()
}

func TestProcessRocketExplodedMessage(t *testing.T) {

	s := NewMessageTestStage(t)

	// Given
	s.ATestRocket()
	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(1),
		WithRocketInitialSpeed(500),
		WithRocketType("Falcon-9"),
		WithRocketMission("ARTEMIS"),
		WithMessageType("RocketLaunched"),
		WithTimeSent(time.Now().UTC()))

	s.NoError()

	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(2),
		WithRocketExplodedReason("Engine failure"),
		WithMessageType("RocketExploded"),
		WithTimeSent(time.Now().UTC()))

	s.NoError()

	// When
	s.SomeTimePasses(2 * time.Second)

	// Then
	s.ASnapshotIsAvailable(WithRocketAggregateID(s.testRocketID),
		WithRocketAggregateSpeed(500),
		WithRocketAggregateType("Falcon-9"),
		WithRocketAggregateMission("ARTEMIS"),
		WithRocketAggregateExplodedReason("Engine failure"),
		WithRocketAggregateSecuenceNumber(2))

	s.NoError()
}

func TestProcessOutOfOrderMessage(t *testing.T) {

	s := NewMessageTestStage(t)

	// Given
	s.ATestRocket()
	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(1),
		WithRocketInitialSpeed(500),
		WithRocketType("Falcon-9"),
		WithRocketMission("ARTEMIS"),
		WithMessageType("RocketLaunched"),
		WithTimeSent(time.Now().UTC()))

	s.NoError()

	// When
	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(3), // out of order
		WithRocketSpeedIncreasedBy(200),
		WithMessageType("RocketSpeedIncreased"),
		WithTimeSent(time.Now().UTC()))

	s.NoError()

	s.SomeTimePasses(2 * time.Second)

	// Then
	s.ASnapshotIsAvailable(WithRocketAggregateID(s.testRocketID),
		WithRocketAggregateSpeed(500), // speed should not have changed
		WithRocketAggregateType("Falcon-9"),
		WithRocketAggregateMission("ARTEMIS"),
		WithRocketAggregateExplodedReason(""),
		WithRocketAggregateSecuenceNumber(1))

	s.NoError()

	// When the missing message is sent
	s.ARocketMessageIsSent(
		WithRocketID(s.testRocketID),
		WithMessageNumber(2), // now the missing message
		WithRocketSpeedIncreasedBy(100),
		WithMessageType("RocketSpeedIncreased"),
		WithTimeSent(time.Now().UTC()))

	s.NoError()

	s.SomeTimePasses(2 * time.Second)

	// Then the snapshot should be updated correctly
	s.ASnapshotIsAvailable(WithRocketAggregateID(s.testRocketID),
		WithRocketAggregateSpeed(800), // speed should now reflect both messages
		WithRocketAggregateType("Falcon-9"),
		WithRocketAggregateMission("ARTEMIS"),
		WithRocketAggregateExplodedReason(""),
		WithRocketAggregateSecuenceNumber(3))

	s.NoError()
}

func TestGetUnknowSnapshot(t *testing.T) {

	s := NewMessageTestStage(t)

	// Given
	s.ATestRocket()

	// When no message is sent for it

	// Then
	s.NoSnapshotIsAvailable()

}
