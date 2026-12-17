package org.bigbluebutton.api

import java.lang.reflect.{ InvocationHandler, Method, Proxy }
import java.util.concurrent.CopyOnWriteArrayList

import org.bigbluebutton.api.domain.Meeting
import org.bigbluebutton.api2.IBbbWebApiGWApp
import org.scalatest.flatspec.AnyFlatSpec
import org.scalatest.matchers.should.Matchers

class MeetingServiceResendCreateTest extends AnyFlatSpec with Matchers {

  // A gateway that records the meeting IDs it is asked to create.
  private def recordingGw(created: CopyOnWriteArrayList[String]): IBbbWebApiGWApp =
    Proxy.newProxyInstance(
      classOf[IBbbWebApiGWApp].getClassLoader,
      Array(classOf[IBbbWebApiGWApp]),
      new InvocationHandler {
        def invoke(proxy: AnyRef, method: Method, args: Array[AnyRef]): AnyRef = {
          if (method.getName == "createMeeting") created.add(args(0).asInstanceOf[String])
          null
        }
      }
    ).asInstanceOf[IBbbWebApiGWApp]

  "resendCreateMeeting" should "send the meeting's create to akka-apps again" in {
    val created = new CopyOnWriteArrayList[String]()
    val service = new MeetingService()
    service.setGw(recordingGw(created))
    val meeting = new Meeting.Builder("ext-id", "183f0bf3a0982a127bdb8161e0c44eb696b3e75c-1531155809613",
      System.currentTimeMillis()).build()

    service.resendCreateMeeting(meeting)

    created.toArray.toSeq should be(Seq(meeting.getInternalId))
  }
}
