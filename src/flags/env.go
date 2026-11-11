package flags

import "github.com/golang/glog"

func applyEnvironmentVariableFlags() {
	getEnvironmentVariableOrFlag("INTERVAL", Interval)

	getEnvironmentVariableOrFlag("URL", Url)
	getEnvironmentVariableOrFlag("ASSET_PREFIX_OVERRIDE", AssetPrefixOverride)
	getEnvironmentVariableOrFlag("BUILD_ID_OVERRIDE", BuildIdOverride)
	getEnvironmentVariableOrFlag("FETCH_MODE", FetchMode)
	getEnvironmentVariableOrFlag("CACHE_PATH", CachePath)
	if err := getEnvironmentVariableOrFlag("CACHE_MAX_AGE", CacheMaxAge); err != nil {
		glog.Fatalf("Invalid CACHE_MAX_AGE: %v", err)
	}
	if err := getEnvironmentVariableOrFlag("CACHE_MAX_SIZE", CacheMaxSize); err != nil {
		glog.Fatalf("Invalid CACHE_MAX_SIZE: %v", err)
	}
	getEnvironmentVariableOrFlag("OUTPUT_PATH", OutputPath)
	getEnvironmentVariableOrFlag("CLEAR_CACHE", ClearCache)
	getEnvironmentVariableOrFlag("CLEAR_OUTPUT", ClearOutput)
	getEnvironmentVariableOrFlag("SHOULD_LOCK_CACHE", ShouldLockCache)
	getEnvironmentVariableOrFlag("SHOULD_INITIALIZE_HASH_MAP", ShouldInitializeHashMap)

	getEnvironmentVariableOrFlag("SEND_GRID_API_KEY", SendGridApiKey)
	getEnvironmentVariableOrFlag("SEND_GRID_FROM", SendGridFrom)
	getEnvironmentVariableOrFlag("SEND_GRID_FROM_EMAIL", SendGridFromEmail)
	getEnvironmentVariableOrFlag("SEND_GRID_MAILING_LIST", SendGridMailingList)

	getEnvironmentVariableOrFlag("SNS_TOPIC_ARN", SnsTopicArn)
	getEnvironmentVariableOrFlag("AWS_CREDENTIALS_FROM_PROFILE", AwsCredentialsFromProfile)

	getEnvironmentVariableOrFlag("DISCORD_WEBHOOK_URI", DiscordWebHookUri)
	getEnvironmentVariableOrFlag("DISCORD_ALERT_ROLE_ID", DiscordAlertRoleId)
}
