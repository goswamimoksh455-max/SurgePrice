// FILE: simulator/internal/models/weather.go
package models

type WeatherCondition string

const (
	WeatherClear     WeatherCondition = "clear"
	WeatherCloudy    WeatherCondition = "cloudy"
	WeatherLightRain WeatherCondition = "light_rain"
	WeatherHeavyRain WeatherCondition = "heavy_rain"
	WeatherSnow      WeatherCondition = "snow"
	WeatherStorm     WeatherCondition = "storm"
	WeatherFog       WeatherCondition = "fog"
	WeatherHeatWave  WeatherCondition = "heat_wave"
	WeatherFreezing  WeatherCondition = "freezing"
)

var WeatherSeverityMap = map[WeatherCondition]float64{
	WeatherClear:     0.0,
	WeatherCloudy:    0.05,
	WeatherLightRain: 0.3,
	WeatherHeavyRain: 0.6,
	WeatherSnow:      0.7,
	WeatherStorm:     0.9,
	WeatherFog:       0.5,
	WeatherHeatWave:  0.4,
	WeatherFreezing:  0.65,
}
