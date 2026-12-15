package org.bigbluebutton.core.models

/**
 * Per-user cooldown for a breakout room's "call moderator", which posts a system
 * message in the parent meeting's public chat. A user's call is admitted when
 * their last admitted call is at least cooldownMs old; a refused call does not
 * restart the cooldown.
 *
 * Each meeting owns one instance and only its MeetingActor thread touches it,
 * so no locking is needed (same assumption as PresentationUploadTokenRateLimiter).
 * It holds one timestamp per user who called, and goes away with the meeting.
 */
class CallModeratorCooldown {

  // userId -> time (ms) of the user's last admitted call
  private var lastCall: Map[String, Long] = Map.empty

  /**
   * Returns true, and records nowMs, when the user may call now. A cooldownMs of
   * 0 or less disables the cooldown and always admits.
   */
  def allow(userId: String, nowMs: Long, cooldownMs: Long): Boolean = {
    if (cooldownMs <= 0) {
      true
    } else if (lastCall.get(userId).exists(nowMs - _ < cooldownMs)) {
      false
    } else {
      lastCall = lastCall.updated(userId, nowMs)
      true
    }
  }
}
