package org.bigbluebutton.core.apps.users

import org.bigbluebutton.common2.msgs._
import org.bigbluebutton.core.models.Users2x
import org.bigbluebutton.core.running.{ MeetingActor }

trait UnmuteRequestAnswerEvtMsgHdlr {
  this: MeetingActor =>

  // A user answers only their own unmute request: an answer naming another user
  // leaves that user's request pending.
  def handleUnmuteRequestAnswer(msg: UnmuteRequestAnswerEvtMsg) {
    if (msg.body.userId != msg.header.userId) {
      log.warning(
        "Ignoring unmute request answer from user {} in meeting {}: it names user {}",
        msg.header.userId, liveMeeting.props.meetingProp.intId, msg.body.userId
      )
    } else {
      Users2x.resetUserUnmuteRequested(liveMeeting.users2x, msg.body.userId)
    }
  }
}
