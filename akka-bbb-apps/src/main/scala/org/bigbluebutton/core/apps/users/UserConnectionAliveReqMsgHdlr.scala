package org.bigbluebutton.core.apps.users

import org.bigbluebutton.common2.msgs._
import org.bigbluebutton.core.apps.RightsManagementTrait
import org.bigbluebutton.core.db.UserConnectionStatusDAO
import org.bigbluebutton.core.models.Users2x
import org.bigbluebutton.core.running.{ LiveMeeting, OutMsgRouter }

trait UserConnectionAliveReqMsgHdlr extends RightsManagementTrait {
  this: UsersApp =>

  val liveMeeting: LiveMeeting
  val outGW: OutMsgRouter

  def handleUserConnectionAliveReqMsg(msg: UserConnectionAliveReqMsg): Unit = {
    log.info("handleUserConnectionAliveReqMsg: networkRttInMs={} userId={} serverRequestId={}", msg.body.networkRttInMs, msg.body.userId, msg.body.serverRequestId)

    val traceLog = {
      if (msg.body.traceLog != "") {
        log.info(
          "Received {} meetingId={} userId={}",
          msg.body.traceLog,
          liveMeeting.props.meetingProp.intId,
          msg.body.userId
        )

        msg.body.traceLog + "@bbbapps|" + java.time.Instant.now().toString
      } else {
        ""
      }
    }

    for {
      user <- Users2x.findWithIntId(liveMeeting.users2x, msg.body.userId)
    } yield {
      UserConnectionStatusDAO.updateUserAlive(
        user.meetingId,
        user.intId,
        msg.body.sessionToken,
        msg.body.clientSessionUUID,
        msg.body.serverRequestId,
        msg.body.networkRttInMs,
        msg.body.applicationRttInMs,
        traceLog,
        getLevelFromRtt(msg.body.networkRttInMs)
      )
    }
  }

  // The levels are the server's (application.conf, connectionStatus), not the client's settings.
  def getLevelFromRtt(networkRttInMs: Double): String =
    ConnectionStatusSettings.server.levelFromRtt(networkRttInMs)

}
