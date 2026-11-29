// English admin dictionary: /admin and /login only.
// Imported for its side effect by #lib/i18n/admin.js, so it lands in the
// admin route chunk instead of the kiosk bundle.
const enAdmin = {
	'admin.nav.admin': 'Admin',
	'admin.nav.dashboard': 'Dashboard',
	'admin.nav.images': 'Images',
	'admin.nav.network': 'Network',
	'admin.nav.settings': 'Settings',
	'admin.nav.logout': 'Log out',

	// Settings › interface language. Deliberately separate from the clock locale.
	'settings.language.help':
		'Used by the admin page and the kiosk overlay. Dates and times keep using the clock locale.',
	'settings.language.auto': 'Match browser',

	// Dashboard.
	'admin.dashboard.title': 'Dashboard',
	'admin.dashboard.subtitle': 'A glance at what your frame is doing right now.',
	'admin.dashboard.weather': 'Weather',
	'admin.dashboard.sensors': 'Sensors',
	'admin.dashboard.library': 'Library',
	'admin.dashboard.libraryLocal': 'Local photos',
	'admin.dashboard.syncIssue': 'Sync issue',
	'admin.dashboard.noData': 'No data',
	'admin.dashboard.humidity': '{value}% humidity',
	'admin.dashboard.sensorsNone': 'none yet',
	'admin.dashboard.sensorsFresh': 'all fresh',
	// `tp()` looks up `<key>.one` / `<key>.other`; the bare key is the fallback.
	'admin.dashboard.sensorsStale': '{count} stale',
	'admin.dashboard.sensorsStale.one': '{count} stale',
	'admin.dashboard.sensorsStale.other': '{count} stale',
	'admin.dashboard.screenOn': 'Screen on',
	'admin.dashboard.screenOff': 'Screen off',
	'admin.dashboard.screenLoadFailed': 'Could not load screen state: {error}',
	'admin.dashboard.sensorReadings': 'Sensor readings',
	'admin.dashboard.sensorsEmpty': 'No readings yet. They appear here as sensors report.',
	'admin.dashboard.system': 'System',
	'admin.dashboard.about': 'About this frame',
	'admin.dashboard.version': 'Version',
	'admin.dashboard.uptime': 'Uptime',
	'admin.dashboard.hostname': 'Hostname',
	'admin.dashboard.ipAddress': 'IP address',
	'admin.dashboard.cpuTemp': 'CPU temp',
	'admin.dashboard.memory': 'Memory',
	'admin.dashboard.systemUptime': 'System uptime',
	'admin.dashboard.power': 'Power',
	'admin.dashboard.undervoltage': 'Undervoltage',
	'admin.dashboard.restartPending': 'Restarting applies your pending settings changes.',

	// Settings › Essentials (always-open section).
	'admin.settings.essentials.title': 'Essentials',
	'admin.settings.essentials.interval': 'Advance photo every',
	'admin.settings.essentials.shuffle': 'Shuffle photos',
	'admin.settings.essentials.splitScreen': 'Split-screen pairing',
	'admin.settings.essentials.blankAfter': 'Turn screen off when idle',
	'admin.settings.essentials.blankAfterHelp': 'A motion sensor wakes the screen after it blanks.',
	'admin.settings.essentials.never': 'Never',
	'admin.settings.essentials.motionHint':
		'Add a motion sensor to enable idle blanking. Without one, the screen could not wake again.',
	'admin.settings.essentials.interfaceLanguage': 'Interface language',
	'admin.settings.essentials.clockLanguage': 'Clock language',
	'admin.settings.essentials.clockLanguageHelp': 'Date and clock format on the frame.',
	'admin.settings.essentials.timezone': 'Time zone',
	'admin.settings.essentials.timezoneHelp':
		'Time zone for the clock and date on the frame. Leave as browser default to follow the device.',
	'admin.settings.essentials.hideClockDate': 'Hide clock and date',
	'admin.settings.essentials.readingLabels': 'Reading labels',
	'admin.settings.essentials.readingLabelsHelp':
		'Captions under the readings on the frame, in your own words. Leave one empty to hide it.',
	'admin.settings.essentials.labelOutside': 'Outside',
	'admin.settings.essentials.labelInside': 'Inside',
	'admin.settings.essentials.labelHumidity': 'Humidity',
	'admin.settings.essentials.ariaOutside': 'Outside reading label',
	'admin.settings.essentials.ariaInside': 'Inside reading label',
	'admin.settings.essentials.ariaHumidity': 'Humidity reading label',

	// Settings page shell.
	'admin.settings.title': 'Settings',
	'admin.settings.subtitle': 'Tune how your frame looks and behaves.',
	'admin.settings.manual': 'Manual',
	'admin.settings.loadFailed': 'Failed to load configuration. Check the server logs.',
	'admin.settings.restartBanner': 'Some changes take effect after a restart.',
	'admin.settings.section.display': 'Display',
	'admin.settings.section.library': 'Photo library',
	'admin.settings.section.weather': 'Weather',
	'admin.settings.section.mqtt': 'Home Assistant',
	'admin.settings.section.sensors': 'Sensors',
	'admin.settings.section.system': 'System',
	'admin.settings.section.updates': 'Software updates',
	'admin.settings.section.security': 'Security',
	'admin.settings.issue': '{count} issue',
	'admin.settings.issue.one': '{count} issue',
	'admin.settings.issue.other': '{count} issues',
	'admin.settings.revertAria': 'Revert {label}',
	'admin.settings.fixIssues': 'Fix {count} issue to save',
	'admin.settings.fixIssues.one': 'Fix {count} issue to save',
	'admin.settings.fixIssues.other': 'Fix {count} issues to save',
	'admin.settings.unsaved': 'Unsaved changes',
	'admin.settings.discard': 'Discard',
	'admin.settings.saving': 'Saving…',

	// Verbs shared by dialogs and buttons.
	'admin.settings.display.backend': 'Backend',
	'admin.settings.display.backendHelp':
		'wlopm (default) toggles the panel via the compositor. vcgencmd is the legacy path.',
	'admin.settings.display.output': 'Wayland output',
	'admin.settings.display.outputHelp':
		'Display connector name, e.g. HDMI-A-1. Pick a connected display or type one.',
	'admin.settings.display.rotation': 'Rotation',
	'admin.settings.display.rotationHelp':
		'Physical screen rotation, applied live. In portrait, portrait photos fill the screen and landscape photos pair up.',
	'admin.settings.display.rotationLandscape': 'Landscape (0°)',
	'admin.settings.display.rotationLeft': 'Portrait, rotated left (90°)',
	'admin.settings.display.rotationUpsideDown': 'Upside down (180°)',
	'admin.settings.display.rotationRight': 'Portrait, rotated right (270°)',
	'admin.settings.display.rotationHint':
		'Screen rotation requires an updated install. Rerun the install script to enable it.',

	// Settings › Photo library.
	'admin.settings.library.backend': 'Backend',
	'admin.settings.library.backendHelp':
		'Local uploads, a synced Immich album, a folder mounted from a NAS share, or a WebDAV server.',
	'admin.settings.library.backendName.fs': 'Local uploads',
	'admin.settings.library.backendName.immich': 'Immich album',
	'admin.settings.library.backendName.localdir': 'Mounted folder (NAS)',
	'admin.settings.library.backendName.webdav': 'WebDAV server',
	'admin.images.subtitleLocalDir':
		'Photos are synced from a folder mounted on the frame; manage them on the NAS.',
	'admin.images.localDirAlbum': 'Mounted folder (NAS)',
	'admin.images.localDirManaged':
		'Photos are copied from the mounted folder. Changes there show up after the next sync.',
	'admin.dashboard.libraryLocalDir': 'NAS folder',
	'admin.settings.library.localDir': 'Folder to scan',
	'admin.settings.library.localDirHelp':
		'Mount the NAS share on the frame first (see the NAS album guide); the frame only reads from it.',
	'admin.settings.library.recursive': 'Include subfolders',
	'admin.settings.library.maxDepth': 'Subfolder depth',
	'admin.settings.library.maxDepthHelp': 'How many folder levels below the root to scan.',
	'admin.settings.library.webdavUrl': 'Collection URL',
	'admin.settings.library.webdavUrlHelp':
		'The WebDAV folder that holds the photos, e.g. https://nas.example.com/dav/Photos. Use https — basic auth sends the password in clear text.',
	'admin.settings.library.webdavUsername': 'Username',
	'admin.settings.library.webdavPassword': 'Password',
	'admin.settings.library.webdavSubdir': 'Subfolder',
	'admin.settings.library.webdavSubdirHelp':
		'Optional folder below the URL, such as 2024. Leave blank to read the URL itself.',
	'admin.images.subtitleWebdav':
		'Photos are synced from a WebDAV folder; manage them on that server.',
	'admin.images.webdavAlbum': 'WebDAV folder',
	'admin.images.webdavManaged':
		'Photos are downloaded from the WebDAV server. Changes there show up after the next sync.',
	'admin.images.emptyRemoteWebdav':
		'Add photos to the WebDAV folder and they’ll appear here after the next sync.',
	'admin.settings.library.imagesDir': 'Images directory',
	'admin.settings.library.imagesDirHelp': 'Folder on the frame the photos are read from.',
	'admin.settings.library.shareUrl': 'Share URL',
	'admin.settings.library.shareUrlHelp':
		'Link to an Immich shared album. Both /share/… and custom /s/… links work.',
	'admin.settings.library.sharePassword': 'Share password',
	'admin.settings.library.noPassword': 'No password set',
	'admin.settings.library.syncInterval': 'Sync interval',
	'admin.settings.library.downscale': 'Long edge limit for synced images',
	'admin.settings.library.downscaleHelp':
		'Photos pulled from a remote album are reduced to this long edge in pixels; 0 keeps originals. Uploads are already compressed in the browser and are not affected.',

	// Settings › Weather.
	'admin.settings.weather.provider': 'Data source',
	// Shown inside the dropdown: a bare provider id ("sojson") means nothing to most users.
	'admin.settings.weather.providerName.openmeteo': 'Open-Meteo (no key)',
	'admin.settings.weather.providerName.qweather': 'QWeather',
	'admin.settings.weather.providerName.amap': 'AMap',
	'admin.settings.weather.providerName.sojson': 'sojson (third party)',
	'admin.settings.weather.providerName.openweathermap': 'OpenWeatherMap',
	'admin.settings.weather.providerName.mock': 'Mock (dev only)',
	'admin.settings.weather.providerHelp.openmeteo': 'No API key needed; uses the coordinates below.',
	'admin.settings.weather.providerHelp.qweather':
		'Needs your account-specific API host and key. The public domains are rejected.',
	'admin.settings.weather.providerHelp.amap':
		'Needs a "Web service" key and a district code (adcode).',
	'admin.settings.weather.providerHelp.sojson':
		'Third-party aggregator over plain HTTP. Free but may break without notice.',
	'admin.settings.weather.providerHelp.openweathermap':
		'Needs an API key. Kept for setups that already use it.',
	'admin.settings.weather.providerHelp.mock':
		'Development only: fixed readings, no network access.',
	'admin.settings.weather.apiKey': 'API key',
	'admin.settings.weather.keyRemoved': 'API key will be removed on save.',
	'admin.settings.weather.host': 'API host',
	'admin.settings.weather.hostHelp':
		'Account-specific QWeather host, e.g. abcdef.re.qweatherapi.com.',
	'admin.settings.weather.cityCode': 'City code',
	'admin.settings.weather.cityCodeHelp':
		'Nine digits starting with 101, e.g. 101010100. Pasting the city page URL works: the code is extracted.',
	'admin.settings.weather.cityCodeLink': 'Look up a city code',
	'admin.settings.weather.adcode': 'District code or place name',
	'admin.settings.weather.adcodeHelp':
		'Six-digit code (e.g. 450100) or a place name such as 南宁, which the frame resolves itself. Pasting a URL that contains the code also works.',
	'admin.settings.weather.adcodeLink': 'Look up a district code',
	'admin.settings.weather.latitude': 'Latitude',
	'admin.settings.weather.longitude': 'Longitude',
	'admin.settings.weather.pollInterval': 'Poll interval',
	'admin.settings.weather.retryInterval': 'Retry interval',
	'admin.settings.weather.retryHelp':
		'First delay after a failed poll. Backs off up to the poll interval.',
	'admin.settings.weather.units': 'Units',

	// Settings › Home Assistant bridge (MQTT).
	'admin.settings.mqtt.broker': 'Broker',
	'admin.settings.mqtt.clientId': 'Client ID',
	'admin.settings.mqtt.clientIdHelp': 'Identifies this frame to the broker. Keep it unique.',
	'admin.settings.mqtt.username': 'Username',
	'admin.settings.mqtt.password': 'Password',
	'admin.settings.mqtt.bridge': 'Home Assistant bridge',
	'admin.settings.mqtt.bridgeHint': 'Set a broker to enable',
	'admin.settings.mqtt.nodeId': 'Node ID',
	'admin.settings.mqtt.nodeIdHelp': 'HA device id and unique-id prefix for this frame.',
	'admin.settings.mqtt.baseTopic': 'Base topic',
	'admin.settings.mqtt.baseTopicHelp': 'Namespace for state, availability, and command topics.',
	'admin.settings.mqtt.discoveryPrefix': 'Discovery prefix',
	'admin.settings.mqtt.discoveryPrefixHelp': 'Home Assistant discovery prefix (config topics).',
	'admin.settings.mqtt.staleAfter': 'Stale after',
	'admin.settings.mqtt.staleAfterHelp':
		'Report a sensor offline in HA if no reading arrives within this. Never keeps it online.',

	// Settings › Sensors.
	'admin.settings.sensors.list': 'Sensors',
	'admin.settings.sensors.empty': 'No sensors yet.',
	'admin.settings.sensors.edit': 'Edit {id}',
	'admin.settings.sensors.delete': 'Delete {id}',
	'admin.settings.sensors.bluetoothAdapter': 'Bluetooth adapter',
	'admin.settings.sensors.bluetoothAdapterHelp':
		'HCI device used for BLE sensors. Pick a detected adapter or type one.',
	'admin.settings.sensors.add': 'Add sensor',
	'admin.settings.sensors.addTitle': 'Add sensor',
	'admin.settings.sensors.editTitle': 'Edit sensor',
	'admin.settings.sensors.idInUse': 'ID "{id}" is already in use',
	'admin.settings.sensors.roleKindConflict':
		'Role "{role}" already has a "{kind}" reading from sensor "{id}"',
	'admin.settings.sensors.typeBle': 'Bluetooth',
	'admin.settings.sensors.typeMqtt': 'MQTT',
	'admin.settings.sensors.typeMock': 'Mock',

	// Sensors › BLE source fields.
	'admin.settings.ble.mac': 'MAC address',
	'admin.settings.ble.addressType': 'Address type',
	'admin.settings.ble.pollInterval': 'Poll interval',
	'admin.settings.ble.resetAfter': 'Reset after',
	'admin.settings.ble.resetHelp':
		'Power-cycle the adapter after this long without a reading (Off disables it).',
	'admin.settings.ble.characteristics': 'Characteristics',
	'admin.settings.ble.kind': 'Kind',
	'admin.settings.ble.decoder': 'Decoder',

	// Sensors › MQTT source fields.
	'admin.settings.mqttSensor.topic': 'Topic',
	'admin.settings.mqttSensor.topicHelp': "MQTT topic this sensor's readings are published on.",
	'admin.settings.mqttSensor.kind': 'Kind',
	'admin.settings.mqttSensor.parser': 'Parser',
	'admin.settings.mqttSensor.parserHelp': 'How to decode the payload into a value.',
	'admin.settings.mqttSensor.jsonField': 'JSON field',
	'admin.settings.mqttSensor.jsonFieldHelp':
		'Extract a value by dotted path, e.g. main.temp. Leave blank for raw payload.',

	// Sensors › built-in mock source.
	'admin.settings.mock.readings': 'Readings',
	'admin.settings.mock.kind': 'Kind',
	'admin.settings.mock.value': 'Value',
	'admin.settings.mock.delta': 'Delta',
	'admin.settings.mock.pollInterval': 'Poll interval',

	// Sensors › edit dialog.
	'admin.settings.sensorDialog.id': 'ID',
	'admin.settings.sensorDialog.idHelp': 'Unique name for this sensor.',
	'admin.settings.sensorDialog.role': 'Role',
	'admin.settings.sensorDialog.roleHelp': 'Groups readings on the frame, e.g. inside or outside.',
	'admin.settings.sensorDialog.type': 'Type',
	'admin.settings.sensorDialog.typeHelp':
		'Bluetooth (BLE), an MQTT topic, or a built-in mock source.',

	// Settings › screen schedule.
	'admin.settings.schedule.title': 'Screen schedule',
	'admin.settings.schedule.help': "Uses the frame's time zone. Works without a motion sensor.",
	'admin.settings.schedule.clear': 'Clear {id} time',
	'admin.settings.schedule.offAt': 'Turn off at',
	'admin.settings.schedule.onAt': 'Turn on at',

	// Settings › software updates.
	'admin.settings.updates.intro':
		'The frame checks for updates on its own; install them from the dashboard when one appears. These settings control automatic installs and where releases come from.',
	'admin.settings.updates.auto': 'Automatic updates',
	'admin.settings.updates.autoHelp':
		'Install same-version-line updates overnight. Takes effect after a restart.',
	'admin.settings.updates.tokenRemoved': 'Token will be removed on save.',
	'admin.settings.updates.checkTime': 'Check time',
	'admin.settings.updates.checkTimeHelp':
		"Hour of day (frame's local time) to check and install automatically.",
	'admin.settings.updates.advanced': 'Advanced. Most frames never need these.',
	'admin.settings.updates.releaseSource': 'Release source',
	'admin.settings.updates.releaseSourceHelp':
		'GitHub repo (owner/name) to fetch releases from. Leave blank to track the official releases.',
	'admin.settings.updates.accessToken': 'Access token',
	'admin.settings.updates.nonePublic': 'None (public repo)',

	// Settings › System.
	'admin.settings.system.logLevel': 'Log level',
	'admin.settings.system.logLevelHelp':
		"Verbosity of the frame's logs. Applies immediately, no restart needed.",

	// Settings › Security.
	'admin.settings.security.currentPassword': 'Current password',
	'admin.settings.security.newPassword': 'New password',
	'admin.settings.security.password': 'Password',
	'admin.settings.security.confirmPassword': 'Confirm password',
	'admin.settings.security.reenterPassword': 'Re-enter password',
	'admin.settings.security.unprotected':
		'Unprotected. Anyone on your network or the recovery hotspot can change these settings.',
	'admin.settings.security.tooLong': 'Password must be at most {max} characters.',
	'admin.settings.security.mismatch': 'Passwords do not match.',
	'admin.settings.security.setPassword': 'Set password',
	'admin.settings.security.changePassword': 'Change password',
	'admin.settings.security.disable': 'Disable password protection',
	'admin.settings.security.disableBody':
		'Removes the password. The admin UI becomes open to anyone in range.',
	'admin.settings.security.disableRequires': 'Requires your current password above.',
	'admin.settings.security.disableAction': 'Disable protection',

	// Settings › restart confirmation.
	'admin.settings.restart.title': 'Restart frame?',
	'admin.settings.restart.busy': 'Restarting…',
	'admin.settings.restart.waiting': 'Waiting for the frame to come back online.',
	'admin.settings.restart.body':
		'The frame will restart and be unreachable for a few seconds. Unsaved changes will be lost.',

	// Duration controls (slider + custom editor).
	'admin.settings.duration.custom': 'Custom {label}',
	'admin.settings.duration.amount': '{label}, amount',
	'admin.settings.duration.unit': '{label}, unit',
	'admin.settings.duration.edit': '{label}: {readout}, edit',
	'admin.settings.duration.setCustom': 'Set a custom value',

	// Field chrome shared by every settings card.
	'admin.settings.device.show': 'Show devices',

	// Images page.
	'admin.images.photos': 'Photos',
	'admin.images.statusUnavailable': 'Library status unavailable',
	'admin.images.yourPhotos': 'Your photos',
	'admin.images.empty': 'No photos yet',
	'admin.images.emptyRemote': 'Add photos to your Immich album and they’ll appear here.',
	'admin.images.emptyRemoteLocalDir':
		'Add photos to the mounted folder and they’ll appear here after the next sync.',
	'admin.images.onScreen': 'On screen',
	'admin.images.deleteTitle': 'Delete photo?',
	'admin.images.deleteTitleShort': 'Delete photo',
	'admin.images.deleteManyTitle': 'Delete {count} photos?',
	'admin.images.moveStart': 'Move {name} to start',
	'admin.images.moveUp': 'Move {name} up',
	'admin.images.moveDown': 'Move {name} down',
	'admin.images.moveEnd': 'Move {name} to end',
	'admin.images.subtitleManage': 'Manage the photos shown on your frame.',
	'admin.images.subtitleImmich': 'Your frame mirrors an Immich album.',
	'admin.images.subtitleFs': 'Add photos and manage what plays on your frame.',
	'admin.images.libraryUnreachable': 'Could not reach /api/library.',
	'admin.images.uploadDisabled': 'Uploads and deletes are disabled until status can be confirmed.',
	'admin.images.loadFailed': 'Could not load images: {error}',
	'admin.images.deleteCount': 'Delete {count}',
	'admin.images.arrange': 'Arrange',
	'admin.images.select': 'Select',
	'admin.images.shuffleHintPrefix':
		'Shuffle is on, so this order will not affect playback until you turn it off in',
	'admin.images.shuffleHintSuffix': '.',
	'admin.images.deleting': 'Deleting…',
	'admin.images.deleteBodyPrefix': 'This will permanently delete',
	'admin.images.deleteBodySuffix': '.',
	'admin.images.deleteBulkBody': 'This will permanently delete the selected photos.',
	'admin.images.selectPhoto': 'Select {name}',
	'admin.images.previewPhoto': 'Preview {name}',
	'admin.images.addPhotos': 'Add photos',
	'admin.images.dropHint': 'Drop photos here, or click to choose',
	'admin.images.adding': 'Adding photos',
	'admin.images.addingOf': 'Adding photo {current} of {total}',
	'admin.images.oneOrMany': 'One photo opens the cropper. Several are added uncropped.',
	'admin.images.cropRatio': 'Crop ratio',
	'admin.images.uploaded': 'Image uploaded',
	'admin.images.processFailed': 'Could not process image',
	'admin.images.uploading': 'Uploading…',
	'admin.images.upload': 'Upload',
	'admin.images.uploadOriginal': 'Upload without cropping',
	'admin.images.immichAlbum': 'Immich album',
	'admin.images.waitingFirstSync': 'Waiting for the first sync…',
	'admin.images.syncTrouble': 'Sync had trouble',
	'admin.images.lastTried': 'Last tried {time}',
	'admin.images.synced': 'Synced {time}',
	'admin.images.photosLabel': 'photos',
	'admin.images.immichManaged':
		'Photos are managed in your Immich album. Add or remove them there, and the frame keeps in sync.',
	'admin.images.openAlbum': 'Open album',
	'admin.images.syncing': 'Syncing…',
	'admin.images.syncNow': 'Sync now',

	// About dialog.
	'admin.about.appName': 'Picture Frame',
	'admin.about.tagline': 'A frame for the photos you love.',
	'admin.about.platform': 'Platform',
	'admin.about.licenses': 'Third-party licenses',
	'admin.about.checking': 'Checking…',
	'admin.about.checkUpdates': 'Check for updates',
	'admin.about.docs': 'Documentation',
	'admin.about.licensesFailed': "Couldn't load license notices.",

	// Dashboard extras.
	'admin.dashboard.nowPlaying': 'Now playing',
	'admin.dashboard.waiting': 'Waiting for the slideshow…',
	'admin.dashboard.stale': 'stale',
	'admin.dashboard.manual': 'Manual',
	'admin.dashboard.shuffle': 'Shuffle',
	'admin.dashboard.inOrder': 'In order',
	'admin.dashboard.every': 'Every {value}',

	// Sensor readings (admin dashboard and kiosk overlay).
	'admin.update.available': 'Update available',
	'admin.update.rolledBack': 'Last update was rolled back',
	'admin.update.installTitle': 'Install {version}?',
	'admin.update.updateNow': 'Update now',
	'admin.update.releaseNotes': 'Release notes',
	'admin.update.readyInstall': 'Version {version} is ready to install.',
	'admin.update.lastAttemptFailed': "The last attempt didn't complete. You can try again.",
	'admin.update.rolledBackBodyPrefix':
		"A newer build didn't start, so the frame safely returned to",
	'admin.update.rolledBackBodySuffix': '.',
	'admin.update.installBody':
		"The frame will download and verify the update, then restart into the new version. It will be unreachable for a few seconds. If the new version doesn't start, it rolls back automatically.",
	'admin.update.phaseUpdating': 'Updating…',
	'admin.update.phaseChecking': 'Checking…',
	'admin.update.phaseDownloading': 'Downloading…',
	'admin.update.phaseVerifying': 'Verifying…',
	'admin.update.phaseApplying': 'Applying…',

	// Network page.
	'admin.network.title': 'Network',
	'admin.network.networks': 'Networks',
	'admin.network.hidden': 'Hidden',
	'admin.network.connected': 'Connected',
	'admin.network.saved': 'Saved',
	'admin.network.available': 'Available',
	'admin.network.empty': 'No networks found. Press Scan to search.',
	'admin.network.wpa3Unsupported': 'Pi Zero W radio does not support WPA3-only networks',
	'admin.network.password': 'Password',
	'admin.network.wifiPassword': 'WiFi password',
	'admin.network.connectWait': 'This can take up to 30 seconds.',
	'admin.network.dismiss': 'Dismiss',
	'admin.network.forgetTitle': 'Forget {ssid}?',
	'admin.network.forgetBody': 'The saved password for this network will be removed.',
	'admin.network.hiddenTitle': 'Join a hidden network',
	'admin.network.ssid': 'Network name (SSID)',
	'admin.network.ssidPlaceholder': 'Exact network name',
	'admin.network.openPlaceholder': 'Leave empty for an open network',
	'admin.network.hotspotName': 'Hotspot name (SSID)',
	'admin.network.hotspotPassword': 'Hotspot password',
	'admin.network.noPasswordOpen': 'No password (open hotspot)',
	'admin.network.apFallback': 'AP fallback',
	'admin.network.signalStrength': 'Signal strength {signal}%',
	'admin.network.unavailable': 'WiFi management not available in this environment.',
	'admin.network.scanFailed': 'Scan failed',
	'admin.network.scanFailedBody': 'Could not retrieve network list.',
	'admin.network.connectStartFailed': 'Could not start the connection. Please try again.',
	'admin.network.forgotten': 'Network forgotten',
	'admin.network.forgetFailed': 'Forget failed',
	'admin.network.forget': 'Forget',
	'admin.network.disconnecting': 'Disconnecting from {ssid}',
	'admin.network.forgetActiveAp':
		'The {ap} hotspot will appear shortly. Connect to it to keep configuring.',
	'admin.network.forgetActiveMaybe':
		'The frame will reconnect to another saved network if one is in range, otherwise the {ap} hotspot will appear.',
	'admin.network.forgetActiveNoAp':
		'The frame will reconnect to another saved network if one is in range, otherwise it stays unreachable until a known network returns.',
	'admin.network.connect': 'Connect',
	'admin.network.joinHidden': 'Join hidden',
	'admin.network.scan': 'Scan',
	'admin.network.scanning': 'Scanning…',
	'admin.network.unsupported': 'Unsupported',
	'admin.network.connectTo': 'Connect to {ssid}',
	'admin.network.forgetActiveBody':
		'This is the network the frame is currently using. Forgetting it disconnects the frame.',
	'admin.network.connectingTo': 'Connecting to {ssid}…',
	'admin.network.connectedTo': 'Connected to {ssid}',
	'admin.network.connectFailed': "Couldn't connect to {ssid}",
	'admin.network.passwordChangedHint':
		"If this network's password changed, forget it below and reconnect.",
	'admin.network.checkPassword': 'Check the password and try again.',
	'admin.network.stillTrying': 'Still trying to reach {ssid}…',
	'admin.network.movedHint':
		'If you moved the frame to another network, find it at {hostname}.local.',
	'admin.network.apBodyPrefix':
		"If the frame can't reach a known network it raises its own WiFi hotspot named",
	'admin.network.apBodySuffix': 'Join it from your phone to reconnect the frame to WiFi.',
	'admin.network.apEnabled': 'AP fallback enabled',
	'admin.network.apDisabled': 'AP fallback disabled',
	'admin.network.saveAp': 'Save AP settings',
	'admin.network.hotspotOpenWarning': 'Hotspot will become open (no password) on save.',
	'admin.network.join': 'Join',

	// Duration formatting and validation (shared by every duration control).
	'login.subtitle': 'Enter the admin password to continue.',
	'login.password': 'Password',
	'login.passwordPlaceholder': 'Admin password',
	'login.failed': 'Incorrect password. Please try again.',
	'login.signIn': 'Sign in',
	'login.signingIn': 'Signing in…',

	// Settings validation (client-side, mirrors the Go checks).
	'validation.noId': '(no id)',
	'validation.nameLatitude': 'Latitude',
	'validation.nameLongitude': 'Longitude',
	'validation.required': '{name} is required.',
	'validation.range': '{name} must be between {lo} and {hi}.',
	'validation.macRequired': 'MAC address is required.',
	'validation.characteristicUuid': 'Characteristic {n} needs a UUID.',
	'validation.characteristicKind': 'Characteristic {n} needs a kind.',
	'validation.characteristicDecoder': 'Characteristic {n} needs a decoder.',
	'validation.topicRequired': 'Topic is required.',
	'validation.kindRequired': 'Kind is required.',
	'validation.parserRequired': 'Parser is required.',
	'validation.sensorNoId': 'Sensor needs an ID.',
	'validation.sensorDuplicateId': 'Duplicate sensor ID "{id}".',
	'validation.sensorCollision': 'Collides with "{prior}" on role "{role}", reading "{kind}".',
	'validation.shareUrlRequired': 'Share URL is required for the Immich backend.',
	'validation.brokerRequiredBridge': 'Broker is required when the bridge is enabled.',
	'validation.brokerRequiredSensor': 'Broker is required while an MQTT sensor exists.',
	'validation.brokerScheme': 'Broker must start with tcp://, ssl://, ws:// or wss://.',
	'validation.fieldRequiredBridge': '{label} is required when the bridge is enabled.',
	'validation.issueSensor': 'Sensor {id}: {msg}',
	'validation.issueSchedule': 'Screen schedule: {msg}',
	'validation.weatherProviderUnknown': 'unsupported data source "{provider}"',
	'validation.weatherLocation': 'latitude and longitude are required for QWeather',
	'validation.weatherApiKey': 'an API key is required for {provider}',
	'validation.weatherHost': 'an API host is required for QWeather',
	'validation.weatherCityCode': 'a city code is required for sojson',
	'validation.weatherCityCodeFormat':
		'sojson needs the nine-digit code that starts with 101, e.g. 101010100',
	'validation.weatherAdcode': 'a district code or place name is required for Amap',
	'validation.weatherAdcodeFormat':
		'"{value}" is not a six-digit district code; enter a code such as 450100, or a place name',
	'validation.issueWeather': 'Weather: {msg}',
	'validation.issueLibraryShareUrl': 'Library: Immich share URL is required.',
	'validation.issueLibrary': 'Library: {msg}',
	'validation.nameDownscaleEdge': 'synced image long edge',
	'validation.nameLocalDir': 'album folder',
	'validation.nameMaxDepth': 'subfolder depth',
	'validation.localDirRequired': 'Enter the folder that holds the photos.',
	'validation.webdavUrlRequired': 'Enter the WebDAV collection URL.',
	'validation.webdavUrlScheme': 'The WebDAV URL must start with http:// or https://.',
	'validation.issueMqttBrokerRequired': 'Home Assistant: broker is required.',
	'validation.issueMqttBrokerInvalid': 'Home Assistant: broker address is invalid.',
	'validation.issueMqttNodeId': 'Home Assistant: node id is required.',
	'validation.issueMqttBaseTopic': 'Home Assistant: base topic is required.',
	'validation.issueMqttDiscoveryPrefix': 'Home Assistant: discovery prefix is required.',

	// Toasts raised from lib/ helpers (shared by admin screens).
	'toast.serverError': 'Server returned an error',
	'toast.serverReturned': 'Server returned {status}',
	'toast.unknownError': 'Unknown error',
	'toast.unknown': 'unknown',
	'toast.connectFailed': 'Connect failed',
	'toast.wifiBusy': 'WiFi busy',
	'toast.wifiBusyBody': 'Another connection is in progress.',
	'toast.apConfigureFailed': 'AP configure failed',
	'toast.upToDate': 'Up to date',
	'toast.onLatest': "You're on the latest version.",
	'toast.updateFailed': 'Update failed',
	'toast.updateComplete': 'Update complete',
	'toast.nowRunning': 'Now running {version}.',
	'toast.updateStartFailed': 'Could not start the update',
	'toast.updateServerUnreachable': "Couldn't reach the update server",
	'toast.frameOffline': 'The frame may be offline. It will keep trying.',
	'toast.versionReady': 'Version {version} is ready.',
	'toast.toggleScreenFailed': 'Could not toggle screen',
	'toast.configLoadFailed': 'Failed to load config',
	'toast.configMetaLoadFailed': 'Failed to load config meta',
	'toast.saveFailed': 'Save failed',
	'toast.restartFailed': 'Restart failed',
	'toast.syncStartFailed': 'Could not start sync',
	'toast.syncStarted': 'Sync started',
	'toast.syncSoon': 'New photos will appear shortly.',
	'toast.syncErrors': 'Sync finished with errors',
	'toast.syncComplete': 'Sync complete',
	'toast.syncAlbumCount': '{count} photos in your album',
	'toast.syncAlbumCount.one': '{count} photo in your album',
	'toast.syncAlbumCount.other': '{count} photos in your album',

	// Screen state summaries on the dashboard.
	'screen.offUntil': 'Off. Turns back on at {time}.',
	'screen.offManual': 'Turned off manually.',
	'screen.asleep': 'Asleep. Wakes on motion or activity.',
	'screen.showUntil': 'Showing photos. Turns off at {time}.',
	'screen.showing': 'Showing photos.',
	'toast.deleteImageFailed': 'Could not delete image',
	'toast.deleteImagesFailed': 'Could not delete {count} images',
	'toast.deleteImagesFailed.one': 'Could not delete {count} image',
	'toast.deleteImagesFailed.other': 'Could not delete {count} images',
	'toast.uploadImageFailed': 'Could not upload image',
	'toast.photoOrderSaveFailed': 'Could not save photo order',
	'toast.photosAddedStale': 'Photos added, but the list did not refresh',
	'toast.reloadToSee': 'Reload the page to see them.',

	// Bulk upload feedback.
	'upload.frameStoppedTitle': 'The frame stopped accepting photos',
	'upload.frameStoppedBody': 'Added {added} first. Check the frame, then add the rest.',
	'upload.stoppedTitle': 'Stopped. Added {added}',
	'upload.addedTitle': 'Added {added}',
	'upload.failedBody': 'Could not add {names}.',
	'upload.tooManyTitle': 'Add up to {max} photos at a time',
	'upload.tooManyBody': 'Nothing was added. Select fewer photos and try again.',
	'upload.someLeftOutTitle': 'Some files were left out',
	'upload.someLeftOutBody': 'Only image files can be added.',
	'upload.photoCount': '{count} photos',
	'upload.photoCount.one': '{count} photo',
	'upload.photoCount.other': '{count} photos',
	'upload.moreNames': '{named} and {count} more',

	// Language names are always shown in their own language.
	'language.en': 'English',
	'language.zh-CN': '简体中文'
};

export default enAdmin;
