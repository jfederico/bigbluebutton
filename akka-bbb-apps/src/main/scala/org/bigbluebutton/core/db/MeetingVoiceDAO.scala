package org.bigbluebutton.core.db

import org.bigbluebutton.common2.domain.VoiceProp
import org.bigbluebutton.core2.MeetingStatus2x
import slick.jdbc.PostgresProfile.api._
import slick.lifted.ProvenShape

case class MeetingVoiceDbModel(
    meetingId:   String,
    telVoice:    String,
    voiceConf:   String,
    dialNumber:  String,
    muteOnStart: Boolean
)

class MeetingVoiceDbTableDef(tag: Tag) extends Table[MeetingVoiceDbModel](tag, "meeting_voice") {
  val meetingId = column[String]("meetingId", O.PrimaryKey)
  val telVoice = column[String]("telVoice")
  val voiceConf = column[String]("voiceConf")
  val dialNumber = column[String]("dialNumber")
  val muteOnStart = column[Boolean]("muteOnStart")

  //  def fk_meetingId: ForeignKeyQuery[MeetingDbTableDef, MeetingDbModel] = foreignKey("fk_meetingId", meetingId, TableQuery[MeetingDbTableDef])(_.meetingId)

  override def * : ProvenShape[MeetingVoiceDbModel] = (meetingId, telVoice, voiceConf, dialNumber, muteOnStart) <> (MeetingVoiceDbModel.tupled, MeetingVoiceDbModel.unapply)
}

object MeetingVoiceDAO {
  // The voice conference of each meeting in meetingIds, read synchronously; None if the database cannot be read.
  def findVoiceConfs(meetingIds: Seq[String]): Option[Map[String, String]] = {
    scala.util.Try(
      scala.concurrent.Await.result(
        DatabaseConnection.db.run(
          TableQuery[MeetingVoiceDbTableDef].filter(_.meetingId inSet meetingIds).map(v => (v.meetingId, v.voiceConf)).result
        ),
        scala.concurrent.duration.Duration(30, java.util.concurrent.TimeUnit.SECONDS)
      )
    ).toOption.map(_.toMap)
  }

  def insert(meetingId: String, voiceProp: VoiceProp) = {
    DatabaseConnection.enqueue(
      TableQuery[MeetingVoiceDbTableDef].forceInsert(
        MeetingVoiceDbModel(
          meetingId = meetingId,
          telVoice = voiceProp.telVoice,
          voiceConf = voiceProp.voiceConf,
          dialNumber = voiceProp.dialNumber,
          muteOnStart = voiceProp.muteOnStart
        )
      )
    )
  }

  def updateMuteOnStart(meetingId: String, meetingStatus: MeetingStatus2x) = {
    DatabaseConnection.enqueue(
      TableQuery[MeetingVoiceDbTableDef]
        .filter(_.meetingId === meetingId)
        .map(u => (u.muteOnStart))
        .update((MeetingStatus2x.isMeetingMuted(meetingStatus)))
    )
  }
}
