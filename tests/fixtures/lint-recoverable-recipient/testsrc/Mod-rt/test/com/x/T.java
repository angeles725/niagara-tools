package com.x;
import javax.baja.alarm.BRecoverableRecipient;
class T extends BRecoverableRecipient { protected boolean sendAlarm(BAlarmRecord a) throws Exception { try { x(); } catch (Exception e) { return false; } return true; } }
