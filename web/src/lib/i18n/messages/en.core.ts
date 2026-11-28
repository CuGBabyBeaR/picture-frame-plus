// English core dictionary: shell, kiosk and anything outside /admin.
// Kept apart from the admin dictionary so the kiosk bundle never parses
// ~440 admin-only strings it cannot use.
const enCore = {
	// Generic verbs and states reused across screens.
	'common.save': 'Save',
	'common.cancel': 'Cancel',
	'common.close': 'Close',
	'common.loading': 'Loading…',
	'common.modified': 'Modified',
	'common.revert': 'Revert',
	'common.restartNow': 'Restart now',
	'common.notSet': 'Not set',
	'common.clear': 'Clear',
	'common.secretWillBeRemoved': 'Will be removed on save.',
	'common.restart': 'Restart',
	'common.reboot': 'Reboot',
	'common.shutdown': 'Shut down',
	'common.ok': 'OK',
	'common.off': 'Off',
	'common.on': 'On',
	'common.never': 'Never',
	'common.add': 'Add',
	'common.selectOrTypeDevice': 'Select or type a device',
	'common.done': 'Done',
	'common.delete': 'Delete',
	'common.stop': 'Stop',
	'common.auto': 'Auto',
	'common.enabled': 'Enabled',
	'common.disabled': 'Disabled',

	// Sensor readings and relative timestamps (dashboard and kiosk).
	'sensor.detected': 'Detected',
	'sensor.clear': 'Clear',
	'time.secondsAgo': '{count}s ago',
	'time.minutesAgo': '{count}m ago',
	'time.hoursAgo': '{count}h ago',

	// Duration editor (settings).
	'duration.day': 'day',
	'duration.hr': 'hr',
	'duration.min': 'min',
	'duration.sec': 'sec',
	'duration.wholeNumber': 'Enter a whole number.',
	'duration.minimum': 'Minimum is {value}.',
	'duration.maximum': 'Maximum is {value}.',
	'duration.range': '{min} to {max}',
	'duration.orZero': '{range}, or 0 for {zero}',

	// Screen schedule summaries (shared by admin and kiosk).
	'schedule.errorSameTime': "Off and on times can't be the same.",
	'schedule.summaryNight': 'Off every night from {off} to {on}.',
	'schedule.summaryDay': 'Off every day from {off} to {on}.',
	'schedule.summaryOffOnly': 'Turns off every day at {off} and stays off until you turn it back on.',
	'schedule.summaryOnOnly': 'Turns on every day at {on}.',
	'schedule.summaryNone': 'No schedule. Set a time to turn the screen off or on every day.',
	'schedule.tomorrow': '{time} tomorrow',

	// Kiosk. The overlay is intentionally text-light, so this is mostly a11y labels.
	'kiosk.prevPhoto': 'Previous photo',
	'kiosk.nextPhoto': 'Next photo',

	// Network status wording, shared by lib/wifi.ts and the network cards. Kept in the
	// core dictionary so lib code does not depend on the lazily registered admin one.
	'net.tileWifi': 'WiFi',
	'net.tileEthernet': 'Ethernet',
	'net.tileUnavailable': 'Unavailable',
	'net.tileHotspot': 'Hotspot',
	'net.tileHotspotMode': 'Hotspot mode',
	'net.tileConnecting': 'Connecting…',
	'net.connected': 'Connected',
	'net.disconnected': 'Disconnected',
	'net.notConnected': 'Not connected',
	'net.securitySecured': '{security} secured',
	'net.openNetwork': 'Open network',
	'net.hotspotActive': 'Hotspot active · join it to set up WiFi',
	'net.startingHotspot': 'Starting hotspot…',
	'net.noSavedNetwork': 'No saved network in range',
	'net.reachableAt': 'Reachable at',
	'net.browserDefault': 'Browser default',
	'net.showTimeZones': 'Show time zones',
	'net.selectLanguage': 'Select a language',
	'net.showLanguages': 'Show languages'
};

export default enCore;
