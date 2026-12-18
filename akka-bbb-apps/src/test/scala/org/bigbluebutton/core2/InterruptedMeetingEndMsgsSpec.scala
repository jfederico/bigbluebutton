package org.bigbluebutton.core2

import org.bigbluebutton.common2.msgs.{ EjectAllFromVoiceConfMsg, MeetingEndedEvtMsg }
import org.bigbluebutton.core2.message.senders.MsgBuilder
import org.scalatest.flatspec.AnyFlatSpec
import org.scalatest.matchers.should.Matchers

class InterruptedMeetingEndMsgsSpec extends AnyFlatSpec with Matchers {

  "buildInterruptedMeetingEndMsgs" should "end the meeting and empty its voice conference" in {
    val msgs = MsgBuilder.buildInterruptedMeetingEndMsgs("m1", Some("71234"))
    msgs.map(_.envelope.name) should be(Seq(MeetingEndedEvtMsg.NAME, EjectAllFromVoiceConfMsg.NAME))
    msgs(1).core.asInstanceOf[EjectAllFromVoiceConfMsg].body.voiceConf should be("71234")
    msgs(1).core.asInstanceOf[EjectAllFromVoiceConfMsg].header.meetingId should be("m1")
  }

  it should "only end the meeting when its voice conference is unknown" in {
    MsgBuilder.buildInterruptedMeetingEndMsgs("m1", None).map(_.envelope.name) should be(Seq(MeetingEndedEvtMsg.NAME))
    MsgBuilder.buildInterruptedMeetingEndMsgs("m1", Some("")).map(_.envelope.name) should be(Seq(MeetingEndedEvtMsg.NAME))
  }
}
