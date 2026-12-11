package org.bigbluebutton.core.apps.users

import com.typesafe.config.{ Config, ConfigFactory }
import org.bigbluebutton.common2.util.YamlUtil

import scala.util.Try

/**
 * The server's connection-alive settings (application.conf, connectionStatus): how often a client
 * sends its heartbeat, the round-trip times that make its connection warning, danger or critical,
 * and how many past statuses are kept per session.
 *
 * They decide when a user is shown as not responding: no heartbeat within heartbeatIntervalMs +
 * rttCriticalMs. They used to be read from the html5 client's settings (public.stats), so another
 * client was judged by html5's numbers and a change to html5's settings changed the server. Now the
 * server owns them, and writes them into each meeting's client settings (withClientSettings) so the
 * html5 client sends its heartbeat at the interval it is judged by.
 */
case class ConnectionStatusSettings(
    heartbeatIntervalMs: Int,
    rttWarningMs:        Int,
    rttDangerMs:         Int,
    rttCriticalMs:       Int,
    historyCap:          Int
) {

  /** A user with no heartbeat for this long is not responding. */
  def notRespondingAfterMs: Int = heartbeatIntervalMs + rttCriticalMs

  /** The status a heartbeat's network round-trip time gives the connection. */
  def levelFromRtt(networkRttInMs: Double): String = networkRttInMs match {
    case rtt if rtt > rttCriticalMs => "critical"
    case rtt if rtt > rttDangerMs   => "danger"
    case rtt if rtt > rttWarningMs  => "warning"
    case _                          => "normal"
  }

  /**
   * The client settings with these values in public.stats (interval, rtt, lastEntriesCap), over any
   * from settings.yml, its override file or the create call: the server decides them.
   */
  def withClientSettings(clientSettings: Map[String, Object]): Map[String, Object] =
    YamlUtil.mergeImmutableMaps(clientSettings, Map[String, Object](
      "public" -> Map[String, Object](
        "stats" -> Map[String, Object](
          "interval" -> Int.box(heartbeatIntervalMs),
          "lastEntriesCap" -> Int.box(historyCap),
          "rtt" -> Map[String, Object](
            "warning" -> Int.box(rttWarningMs),
            "danger" -> Int.box(rttDangerMs),
            "critical" -> Int.box(rttCriticalMs)
          )
        )
      )
    ))
}

object ConnectionStatusSettings {

  /** Today's values, which were html5's defaults. */
  val Defaults: ConnectionStatusSettings = ConnectionStatusSettings(
    heartbeatIntervalMs = 10000,
    rttWarningMs = 500,
    rttDangerMs = 1000,
    rttCriticalMs = 2000,
    historyCap = 20
  )

  /** Reads connectionStatus from config; a missing or non-positive value keeps its default. */
  def fromConfig(config: Config): ConnectionStatusSettings = {
    def positive(path: String, default: Int): Int =
      Try(config.getInt(s"connectionStatus.$path")).toOption.filter(_ > 0).getOrElse(default)

    ConnectionStatusSettings(
      heartbeatIntervalMs = positive("heartbeatIntervalMs", Defaults.heartbeatIntervalMs),
      rttWarningMs = positive("rttWarningMs", Defaults.rttWarningMs),
      rttDangerMs = positive("rttDangerMs", Defaults.rttDangerMs),
      rttCriticalMs = positive("rttCriticalMs", Defaults.rttCriticalMs),
      historyCap = positive("historyCap", Defaults.historyCap)
    )
  }

  /** This server's settings, from application.conf. */
  lazy val server: ConnectionStatusSettings = fromConfig(ConfigFactory.load())
}
