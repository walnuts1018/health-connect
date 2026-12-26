package google

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/shopspring/decimal"
)

type ActiveEnergyExpenditures struct {
	Interval struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
	Kcal *decimal.Decimal `json:"kcal"`
}
type ActiveEnergyExpendituresAggregates struct {
	KcalSum *decimal.Decimal `json:"kcalSum"`
}
type ActiveMinutes struct {
	ActiveMinutesByActivityLevel []struct {
		ActiveMinutes *json.Number `json:"activeMinutes"`
		ActivityLevel *string      `json:"activityLevel"`
	} `json:"activeMinutesByActivityLevel"`
	Interval struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
}
type ActiveMinutesAggregates struct {
	ActiveMinutesRollupByActivityLevel []struct {
		ActiveMinutesSum *json.Number `json:"activeMinutesSum"`
		ActivityLevel    *string      `json:"activityLevel"`
	} `json:"activeMinutesRollupByActivityLevel"`
}
type ActiveZoneMinutes struct {
	ActiveZoneMinutes *json.Number `json:"activeZoneMinutes"`
	HeartRateZone     *string      `json:"heartRateZone"`
	Interval          struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
}
type ActiveZoneMinutesAggregates struct {
	SumInCardioHeartZone  *json.Number `json:"sumInCardioHeartZone"`
	SumInFatBurnHeartZone *json.Number `json:"sumInFatBurnHeartZone"`
	SumInPeakHeartZone    *json.Number `json:"sumInPeakHeartZone"`
}
type ActivityLevels struct {
	ActivityLevelType *string `json:"activityLevelType"`
	Interval          struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
}
type ElevationChanges struct {
	GainMillimeters *json.Number `json:"gainMillimeters"`
	Interval        struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
}
type ElevationChangesAggregates struct {
	GainMillimetersSum *json.Number `json:"gainMillimetersSum"`
}
type BloodGlucoseMeasurements struct {
	BloodGlucoseMilligramsPerDeciliter *decimal.Decimal `json:"bloodGlucoseMilligramsPerDeciliter"`
	MealType                           *string          `json:"mealType"`
	MeasurementSource                  *string          `json:"measurementSource"`
	MeasurementTiming                  *string          `json:"measurementTiming"`
	Notes                              *string          `json:"notes"`
	SampleTime                         struct {
		CivilTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilTime"`
		PhysicalTime *string `json:"physicalTime"`
		UtcOffset    *string `json:"utcOffset"`
	} `json:"sampleTime"`
	Specimen *string `json:"specimen"`
}
type BloodGlucoseMeasurementsAggregates struct {
	BloodGlucoseMilligramsPerDeciliterAvg *decimal.Decimal `json:"bloodGlucoseMilligramsPerDeciliterAvg"`
}
type BodyFatMeasurements struct {
	Percentage *decimal.Decimal `json:"percentage"`
	SampleTime struct {
		CivilTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilTime"`
		PhysicalTime *string `json:"physicalTime"`
		UtcOffset    *string `json:"utcOffset"`
	} `json:"sampleTime"`
}
type BodyFatMeasurementsAggregates struct {
	BodyFatPercentageAvg *decimal.Decimal `json:"bodyFatPercentageAvg"`
}
type HeartRateZoneEnergyAggregates struct {
	CaloriesInHeartRateZones []struct {
		HeartRateZone *string          `json:"heartRateZone"`
		Kcal          *decimal.Decimal `json:"kcal"`
	} `json:"caloriesInHeartRateZones"`
}
type BodyTemperatureMeasurements struct {
	Id                  *string `json:"id"`
	MeasurementLocation *string `json:"measurementLocation"`
	SampleTime          struct {
		CivilTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilTime"`
		PhysicalTime *string `json:"physicalTime"`
		UtcOffset    *string `json:"utcOffset"`
	} `json:"sampleTime"`
	TemperatureCelsius *decimal.Decimal `json:"temperatureCelsius"`
}
type BodyTemperatureMeasurementsAggregates struct {
	TemperatureCelsiusAvg *decimal.Decimal `json:"temperatureCelsiusAvg"`
	TemperatureCelsiusMax *decimal.Decimal `json:"temperatureCelsiusMax"`
	TemperatureCelsiusMin *decimal.Decimal `json:"temperatureCelsiusMin"`
}
type DailyHeartRateVariability struct {
	AverageHeartRateVariabilityMilliseconds *decimal.Decimal `json:"averageHeartRateVariabilityMilliseconds"`
	Date                                    struct {
		Day   *int32 `json:"day"`
		Month *int32 `json:"month"`
		Year  *int32 `json:"year"`
	} `json:"date"`
	DeepSleepRootMeanSquareOfSuccessiveDifferencesMilliseconds *decimal.Decimal `json:"deepSleepRootMeanSquareOfSuccessiveDifferencesMilliseconds"`
	Entropy                                                    *decimal.Decimal `json:"entropy"`
	NonRemHeartRateBeatsPerMinute                              *json.Number     `json:"nonRemHeartRateBeatsPerMinute"`
}
type DailyHeartRateZoneSets struct {
	Date struct {
		Day   *int32 `json:"day"`
		Month *int32 `json:"month"`
		Year  *int32 `json:"year"`
	} `json:"date"`
	HeartRateZones []struct {
		HeartRateZoneType *string      `json:"heartRateZoneType"`
		MaxBeatsPerMinute *json.Number `json:"maxBeatsPerMinute"`
		MinBeatsPerMinute *json.Number `json:"minBeatsPerMinute"`
	} `json:"heartRateZones"`
}
type DailyOxygenSaturation struct {
	AveragePercentage *decimal.Decimal `json:"averagePercentage"`
	Date              struct {
		Day   *int32 `json:"day"`
		Month *int32 `json:"month"`
		Year  *int32 `json:"year"`
	} `json:"date"`
	LowerBoundPercentage        *decimal.Decimal `json:"lowerBoundPercentage"`
	StandardDeviationPercentage *decimal.Decimal `json:"standardDeviationPercentage"`
	UpperBoundPercentage        *decimal.Decimal `json:"upperBoundPercentage"`
}
type DailyRespiratoryRates struct {
	BreathsPerMinute *decimal.Decimal `json:"breathsPerMinute"`
	Date             struct {
		Day   *int32 `json:"day"`
		Month *int32 `json:"month"`
		Year  *int32 `json:"year"`
	} `json:"date"`
}
type DailyRestingHeartRates struct {
	BeatsPerMinute                *json.Number `json:"beatsPerMinute"`
	DailyRestingHeartRateMetadata struct {
		CalculationMethod *string `json:"calculationMethod"`
	} `json:"dailyRestingHeartRateMetadata"`
	Date struct {
		Day   *int32 `json:"day"`
		Month *int32 `json:"month"`
		Year  *int32 `json:"year"`
	} `json:"date"`
}
type DailySleepTemperatures struct {
	BaselineTemperatureCelsius *decimal.Decimal `json:"baselineTemperatureCelsius"`
	Date                       struct {
		Day   *int32 `json:"day"`
		Month *int32 `json:"month"`
		Year  *int32 `json:"year"`
	} `json:"date"`
	NightlyTemperatureCelsius       *decimal.Decimal `json:"nightlyTemperatureCelsius"`
	RelativeNightlyStddev30dCelsius *decimal.Decimal `json:"relativeNightlyStddev30dCelsius"`
}
type DailyVo2Max struct {
	CardioFitnessLevel *string `json:"cardioFitnessLevel"`
	Date               struct {
		Day   *int32 `json:"day"`
		Month *int32 `json:"month"`
		Year  *int32 `json:"year"`
	} `json:"date"`
	Estimated        *bool            `json:"estimated"`
	Vo2Max           *decimal.Decimal `json:"vo2Max"`
	Vo2MaxCovariance *decimal.Decimal `json:"vo2MaxCovariance"`
}
type Distances struct {
	Interval struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
	Millimeters *json.Number `json:"millimeters"`
}
type DistancesAggregates struct {
	MillimetersSum *json.Number `json:"millimetersSum"`
}
type Electrocardiograms struct {
	BeatsPerMinuteAvg *json.Number `json:"beatsPerMinuteAvg"`
	Interval          struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
	LeadNumber        *int32 `json:"leadNumber"`
	MedicalDeviceInfo struct {
		AlgorithmVersion *string `json:"algorithmVersion"`
		DeviceModel      *string `json:"deviceModel"`
		FeatureVersion   *string `json:"featureVersion"`
		FirmwareVersion  *string `json:"firmwareVersion"`
		ServiceVersion   *string `json:"serviceVersion"`
	} `json:"medicalDeviceInfo"`
	MillivoltsScalingFactor *int32   `json:"millivoltsScalingFactor"`
	ResultClassification    *string  `json:"resultClassification"`
	SamplingFrequencyHertz  *int32   `json:"samplingFrequencyHertz"`
	WaveformSamples         []*int32 `json:"waveformSamples"`
}
type Workouts struct {
	ActiveDuration *string `json:"activeDuration"`
	CreateTime     *string `json:"createTime"`
	DisplayName    *string `json:"displayName"`
	ExerciseEvents []struct {
		EventTime         *string `json:"eventTime"`
		EventUtcOffset    *string `json:"eventUtcOffset"`
		ExerciseEventType *string `json:"exerciseEventType"`
	} `json:"exerciseEvents"`
	ExerciseMetadata struct {
		HasGps                *bool        `json:"hasGps"`
		PoolLengthMillimeters *json.Number `json:"poolLengthMillimeters"`
	} `json:"exerciseMetadata"`
	ExerciseType *string `json:"exerciseType"`
	Interval     struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
	MetricsSummary struct {
		ActiveZoneMinutes                *json.Number     `json:"activeZoneMinutes"`
		AverageHeartRateBeatsPerMinute   *json.Number     `json:"averageHeartRateBeatsPerMinute"`
		AveragePaceSecondsPerMeter       *decimal.Decimal `json:"averagePaceSecondsPerMeter"`
		AverageSpeedMillimetersPerSecond *decimal.Decimal `json:"averageSpeedMillimetersPerSecond"`
		CaloriesKcal                     *decimal.Decimal `json:"caloriesKcal"`
		DistanceMillimeters              *decimal.Decimal `json:"distanceMillimeters"`
		ElevationGainMillimeters         *decimal.Decimal `json:"elevationGainMillimeters"`
		HeartRateZoneDurations           struct {
			LightTime    *string `json:"lightTime"`
			ModerateTime *string `json:"moderateTime"`
			PeakTime     *string `json:"peakTime"`
			VigorousTime *string `json:"vigorousTime"`
		} `json:"heartRateZoneDurations"`
		MobilityMetrics struct {
			AvgCadenceStepsPerMinute          *decimal.Decimal `json:"avgCadenceStepsPerMinute"`
			AvgGroundContactTimeDuration      *string          `json:"avgGroundContactTimeDuration"`
			AvgStrideLengthMillimeters        *json.Number     `json:"avgStrideLengthMillimeters"`
			AvgVerticalOscillationMillimeters *json.Number     `json:"avgVerticalOscillationMillimeters"`
			AvgVerticalRatio                  *decimal.Decimal `json:"avgVerticalRatio"`
		} `json:"mobilityMetrics"`
		RunVo2Max        *decimal.Decimal `json:"runVo2Max"`
		Steps            *json.Number     `json:"steps"`
		TotalSwimLengths *decimal.Decimal `json:"totalSwimLengths"`
	} `json:"metricsSummary"`
	Notes          *string `json:"notes"`
	SplitSummaries []struct {
		ActiveDuration *string `json:"activeDuration"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		MetricsSummary struct {
			ActiveZoneMinutes                *json.Number     `json:"activeZoneMinutes"`
			AverageHeartRateBeatsPerMinute   *json.Number     `json:"averageHeartRateBeatsPerMinute"`
			AveragePaceSecondsPerMeter       *decimal.Decimal `json:"averagePaceSecondsPerMeter"`
			AverageSpeedMillimetersPerSecond *decimal.Decimal `json:"averageSpeedMillimetersPerSecond"`
			CaloriesKcal                     *decimal.Decimal `json:"caloriesKcal"`
			DistanceMillimeters              *decimal.Decimal `json:"distanceMillimeters"`
			ElevationGainMillimeters         *decimal.Decimal `json:"elevationGainMillimeters"`
			HeartRateZoneDurations           struct {
				LightTime    *string `json:"lightTime"`
				ModerateTime *string `json:"moderateTime"`
				PeakTime     *string `json:"peakTime"`
				VigorousTime *string `json:"vigorousTime"`
			} `json:"heartRateZoneDurations"`
			MobilityMetrics struct {
				AvgCadenceStepsPerMinute          *decimal.Decimal `json:"avgCadenceStepsPerMinute"`
				AvgGroundContactTimeDuration      *string          `json:"avgGroundContactTimeDuration"`
				AvgStrideLengthMillimeters        *json.Number     `json:"avgStrideLengthMillimeters"`
				AvgVerticalOscillationMillimeters *json.Number     `json:"avgVerticalOscillationMillimeters"`
				AvgVerticalRatio                  *decimal.Decimal `json:"avgVerticalRatio"`
			} `json:"mobilityMetrics"`
			RunVo2Max        *decimal.Decimal `json:"runVo2Max"`
			Steps            *json.Number     `json:"steps"`
			TotalSwimLengths *decimal.Decimal `json:"totalSwimLengths"`
		} `json:"metricsSummary"`
		SplitType      *string `json:"splitType"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"splitSummaries"`
	Splits []struct {
		ActiveDuration *string `json:"activeDuration"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		MetricsSummary struct {
			ActiveZoneMinutes                *json.Number     `json:"activeZoneMinutes"`
			AverageHeartRateBeatsPerMinute   *json.Number     `json:"averageHeartRateBeatsPerMinute"`
			AveragePaceSecondsPerMeter       *decimal.Decimal `json:"averagePaceSecondsPerMeter"`
			AverageSpeedMillimetersPerSecond *decimal.Decimal `json:"averageSpeedMillimetersPerSecond"`
			CaloriesKcal                     *decimal.Decimal `json:"caloriesKcal"`
			DistanceMillimeters              *decimal.Decimal `json:"distanceMillimeters"`
			ElevationGainMillimeters         *decimal.Decimal `json:"elevationGainMillimeters"`
			HeartRateZoneDurations           struct {
				LightTime    *string `json:"lightTime"`
				ModerateTime *string `json:"moderateTime"`
				PeakTime     *string `json:"peakTime"`
				VigorousTime *string `json:"vigorousTime"`
			} `json:"heartRateZoneDurations"`
			MobilityMetrics struct {
				AvgCadenceStepsPerMinute          *decimal.Decimal `json:"avgCadenceStepsPerMinute"`
				AvgGroundContactTimeDuration      *string          `json:"avgGroundContactTimeDuration"`
				AvgStrideLengthMillimeters        *json.Number     `json:"avgStrideLengthMillimeters"`
				AvgVerticalOscillationMillimeters *json.Number     `json:"avgVerticalOscillationMillimeters"`
				AvgVerticalRatio                  *decimal.Decimal `json:"avgVerticalRatio"`
			} `json:"mobilityMetrics"`
			RunVo2Max        *decimal.Decimal `json:"runVo2Max"`
			Steps            *json.Number     `json:"steps"`
			TotalSwimLengths *decimal.Decimal `json:"totalSwimLengths"`
		} `json:"metricsSummary"`
		SplitType      *string `json:"splitType"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"splits"`
	UpdateTime *string `json:"updateTime"`
}
type FloorsClimbed struct {
	Count    *json.Number `json:"count"`
	Interval struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
}
type FloorsClimbedAggregates struct {
	CountSum *json.Number `json:"countSum"`
}
type Foods struct {
	AccessLevel    *string `json:"accessLevel"`
	Brand          *string `json:"brand"`
	DefaultServing struct {
		Amount                               *decimal.Decimal `json:"amount"`
		FoodMeasurementUnit                  *string          `json:"foodMeasurementUnit"`
		FoodMeasurementUnitDisplayName       *string          `json:"foodMeasurementUnitDisplayName"`
		FoodMeasurementUnitDisplayNamePlural *string          `json:"foodMeasurementUnitDisplayNamePlural"`
		Multiplier                           *decimal.Decimal `json:"multiplier"`
	} `json:"defaultServing"`
	Description *string `json:"description"`
	DisplayName *string `json:"displayName"`
	EnergyAvg   struct {
		Kcal             *decimal.Decimal `json:"kcal"`
		UserProvidedUnit *string          `json:"userProvidedUnit"`
	} `json:"energyAvg"`
	EnergyFromFat struct {
		Kcal             *decimal.Decimal `json:"kcal"`
		UserProvidedUnit *string          `json:"userProvidedUnit"`
	} `json:"energyFromFat"`
	EnergyMax struct {
		Kcal             *decimal.Decimal `json:"kcal"`
		UserProvidedUnit *string          `json:"userProvidedUnit"`
	} `json:"energyMax"`
	EnergyMin struct {
		Kcal             *decimal.Decimal `json:"kcal"`
		UserProvidedUnit *string          `json:"userProvidedUnit"`
	} `json:"energyMin"`
	LanguageCode *string `json:"languageCode"`
	MealType     *string `json:"mealType"`
	Nutrients    []struct {
		Nutrient *string `json:"nutrient"`
		Quantity struct {
			Grams            *decimal.Decimal `json:"grams"`
			UserProvidedUnit *string          `json:"userProvidedUnit"`
		} `json:"quantity"`
	} `json:"nutrients"`
	Servings []struct {
		Amount                               *decimal.Decimal `json:"amount"`
		FoodMeasurementUnit                  *string          `json:"foodMeasurementUnit"`
		FoodMeasurementUnitDisplayName       *string          `json:"foodMeasurementUnitDisplayName"`
		FoodMeasurementUnitDisplayNamePlural *string          `json:"foodMeasurementUnitDisplayNamePlural"`
		Multiplier                           *decimal.Decimal `json:"multiplier"`
	} `json:"servings"`
	TotalCarbohydrate struct {
		Grams            *decimal.Decimal `json:"grams"`
		UserProvidedUnit *string          `json:"userProvidedUnit"`
	} `json:"totalCarbohydrate"`
	TotalFat struct {
		Grams            *decimal.Decimal `json:"grams"`
		UserProvidedUnit *string          `json:"userProvidedUnit"`
	} `json:"totalFat"`
}
type FoodMeasurementUnits struct {
	DisplayName       *string `json:"displayName"`
	PluralDisplayName *string `json:"pluralDisplayName"`
}
type HeartRates struct {
	BeatsPerMinute *json.Number `json:"beatsPerMinute"`
	Metadata       struct {
		MotionContext  *string `json:"motionContext"`
		SensorLocation *string `json:"sensorLocation"`
	} `json:"metadata"`
	SampleTime struct {
		CivilTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilTime"`
		PhysicalTime *string `json:"physicalTime"`
		UtcOffset    *string `json:"utcOffset"`
	} `json:"sampleTime"`
}
type HeartRatesAggregates struct {
	BeatsPerMinuteAvg *decimal.Decimal `json:"beatsPerMinuteAvg"`
	BeatsPerMinuteMax *decimal.Decimal `json:"beatsPerMinuteMax"`
	BeatsPerMinuteMin *decimal.Decimal `json:"beatsPerMinuteMin"`
}
type HeartRateVariability struct {
	Metadata struct {
		HighFrequencyPower *decimal.Decimal `json:"highFrequencyPower"`
		LowFrequencyPower  *decimal.Decimal `json:"lowFrequencyPower"`
	} `json:"metadata"`
	RootMeanSquareOfSuccessiveDifferencesMilliseconds *decimal.Decimal `json:"rootMeanSquareOfSuccessiveDifferencesMilliseconds"`
	SampleTime                                        struct {
		CivilTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilTime"`
		PhysicalTime *string `json:"physicalTime"`
		UtcOffset    *string `json:"utcOffset"`
	} `json:"sampleTime"`
	StandardDeviationMilliseconds *decimal.Decimal `json:"standardDeviationMilliseconds"`
}
type HeightMeasurements struct {
	HeightMillimeters *json.Number `json:"heightMillimeters"`
	SampleTime        struct {
		CivilTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilTime"`
		PhysicalTime *string `json:"physicalTime"`
		UtcOffset    *string `json:"utcOffset"`
	} `json:"sampleTime"`
}
type HydrationLogs struct {
	AmountConsumed struct {
		Milliliters      *decimal.Decimal `json:"milliliters"`
		UserProvidedUnit *string          `json:"userProvidedUnit"`
	} `json:"amountConsumed"`
	Interval struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
}
type HydrationLogsAggregates struct {
	AmountConsumed struct {
		MillilitersSum       *decimal.Decimal `json:"millilitersSum"`
		UserProvidedUnitLast *string          `json:"userProvidedUnitLast"`
	} `json:"amountConsumed"`
}
type IrregularRhythmNotifications struct {
	AlertWindows []struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime      *string `json:"endTime"`
		EndUtcOffset *string `json:"endUtcOffset"`
		HeartBeats   []struct {
			BeatsPerMinute *int32 `json:"beatsPerMinute"`
			CivilTime      struct {
				Date struct {
					Day   *int32 `json:"day"`
					Month *int32 `json:"month"`
					Year  *int32 `json:"year"`
				} `json:"date"`
				Time struct {
					Hours   *int32 `json:"hours"`
					Minutes *int32 `json:"minutes"`
					Nanos   *int32 `json:"nanos"`
					Seconds *int32 `json:"seconds"`
				} `json:"time"`
			} `json:"civilTime"`
			PhysicalTime *string `json:"physicalTime"`
			UtcOffset    *string `json:"utcOffset"`
		} `json:"heartBeats"`
		Positive       *bool   `json:"positive"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"alertWindows"`
	Interval struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
	MedicalDeviceInfo struct {
		AlgorithmVersion *string `json:"algorithmVersion"`
		DeviceModel      *string `json:"deviceModel"`
		FeatureVersion   *string `json:"featureVersion"`
		FirmwareVersion  *string `json:"firmwareVersion"`
		ServiceVersion   *string `json:"serviceVersion"`
	} `json:"medicalDeviceInfo"`
}
type NutritionLogs struct {
	Energy struct {
		Kcal             *decimal.Decimal `json:"kcal"`
		UserProvidedUnit *string          `json:"userProvidedUnit"`
	} `json:"energy"`
	EnergyFromFat struct {
		Kcal             *decimal.Decimal `json:"kcal"`
		UserProvidedUnit *string          `json:"userProvidedUnit"`
	} `json:"energyFromFat"`
	Food            *string `json:"food"`
	FoodDisplayName *string `json:"foodDisplayName"`
	Interval        struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
	MealType  *string `json:"mealType"`
	Nutrients []struct {
		Nutrient *string `json:"nutrient"`
		Quantity struct {
			Grams            *decimal.Decimal `json:"grams"`
			UserProvidedUnit *string          `json:"userProvidedUnit"`
		} `json:"quantity"`
	} `json:"nutrients"`
	Serving struct {
		Amount                         *decimal.Decimal `json:"amount"`
		FoodMeasurementUnit            *string          `json:"foodMeasurementUnit"`
		FoodMeasurementUnitDisplayName *string          `json:"foodMeasurementUnitDisplayName"`
	} `json:"serving"`
	TotalCarbohydrate struct {
		Grams            *decimal.Decimal `json:"grams"`
		UserProvidedUnit *string          `json:"userProvidedUnit"`
	} `json:"totalCarbohydrate"`
	TotalFat struct {
		Grams            *decimal.Decimal `json:"grams"`
		UserProvidedUnit *string          `json:"userProvidedUnit"`
	} `json:"totalFat"`
}
type NutritionLogsAggregates struct {
	Energy struct {
		KcalSum              *decimal.Decimal `json:"kcalSum"`
		UserProvidedUnitLast *string          `json:"userProvidedUnitLast"`
	} `json:"energy"`
	EnergyFromFat struct {
		KcalSum              *decimal.Decimal `json:"kcalSum"`
		UserProvidedUnitLast *string          `json:"userProvidedUnitLast"`
	} `json:"energyFromFat"`
	Nutrients []struct {
		Nutrient *string `json:"nutrient"`
		Quantity struct {
			GramsSum             *decimal.Decimal `json:"gramsSum"`
			UserProvidedUnitLast *string          `json:"userProvidedUnitLast"`
		} `json:"quantity"`
	} `json:"nutrients"`
	TotalCarbohydrate struct {
		GramsSum             *decimal.Decimal `json:"gramsSum"`
		UserProvidedUnitLast *string          `json:"userProvidedUnitLast"`
	} `json:"totalCarbohydrate"`
	TotalFat struct {
		GramsSum             *decimal.Decimal `json:"gramsSum"`
		UserProvidedUnitLast *string          `json:"userProvidedUnitLast"`
	} `json:"totalFat"`
}
type OxygenSaturationMeasurements struct {
	Percentage *decimal.Decimal `json:"percentage"`
	SampleTime struct {
		CivilTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilTime"`
		PhysicalTime *string `json:"physicalTime"`
		UtcOffset    *string `json:"utcOffset"`
	} `json:"sampleTime"`
}
type SleepRespiratoryRateSummaries struct {
	DeepSleepStats struct {
		BreathsPerMinute  *decimal.Decimal `json:"breathsPerMinute"`
		SignalToNoise     *decimal.Decimal `json:"signalToNoise"`
		StandardDeviation *decimal.Decimal `json:"standardDeviation"`
	} `json:"deepSleepStats"`
	FullSleepStats struct {
		BreathsPerMinute  *decimal.Decimal `json:"breathsPerMinute"`
		SignalToNoise     *decimal.Decimal `json:"signalToNoise"`
		StandardDeviation *decimal.Decimal `json:"standardDeviation"`
	} `json:"fullSleepStats"`
	LightSleepStats struct {
		BreathsPerMinute  *decimal.Decimal `json:"breathsPerMinute"`
		SignalToNoise     *decimal.Decimal `json:"signalToNoise"`
		StandardDeviation *decimal.Decimal `json:"standardDeviation"`
	} `json:"lightSleepStats"`
	RemSleepStats struct {
		BreathsPerMinute  *decimal.Decimal `json:"breathsPerMinute"`
		SignalToNoise     *decimal.Decimal `json:"signalToNoise"`
		StandardDeviation *decimal.Decimal `json:"standardDeviation"`
	} `json:"remSleepStats"`
	SampleTime struct {
		CivilTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilTime"`
		PhysicalTime *string `json:"physicalTime"`
		UtcOffset    *string `json:"utcOffset"`
	} `json:"sampleTime"`
}
type RunningVo2Max struct {
	RunVo2Max  *decimal.Decimal `json:"runVo2Max"`
	SampleTime struct {
		CivilTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilTime"`
		PhysicalTime *string `json:"physicalTime"`
		UtcOffset    *string `json:"utcOffset"`
	} `json:"sampleTime"`
}
type RunningVo2MaxAggregates struct {
	RateAvg *decimal.Decimal `json:"rateAvg"`
	RateMax *decimal.Decimal `json:"rateMax"`
	RateMin *decimal.Decimal `json:"rateMin"`
}
type SedentaryPeriods struct {
	Interval struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
}
type SedentaryPeriodsAggregates struct {
	DurationSum *string `json:"durationSum"`
}
type SleepSessions struct {
	CreateTime *string `json:"createTime"`
	Interval   struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
	Metadata struct {
		ExternalId     *string `json:"externalId"`
		MainSleep      *bool   `json:"mainSleep"`
		ManuallyEdited *bool   `json:"manuallyEdited"`
		Nap            *bool   `json:"nap"`
		Processed      *bool   `json:"processed"`
		StagesStatus   *string `json:"stagesStatus"`
	} `json:"metadata"`
	OutOfBedSegments []struct {
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"outOfBedSegments"`
	ShortAwakenings []struct {
		CreateTime     *string `json:"createTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
		Type           *string `json:"type"`
		UpdateTime     *string `json:"updateTime"`
	} `json:"shortAwakenings"`
	Stages []struct {
		CreateTime     *string `json:"createTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
		Type           *string `json:"type"`
		UpdateTime     *string `json:"updateTime"`
	} `json:"stages"`
	Summary struct {
		MinutesAfterWakeUp   *json.Number `json:"minutesAfterWakeUp"`
		MinutesAsleep        *json.Number `json:"minutesAsleep"`
		MinutesAwake         *json.Number `json:"minutesAwake"`
		MinutesInSleepPeriod *json.Number `json:"minutesInSleepPeriod"`
		MinutesToFallAsleep  *json.Number `json:"minutesToFallAsleep"`
		StagesSummary        []struct {
			Count   *json.Number `json:"count"`
			Minutes *json.Number `json:"minutes"`
			Type    *string      `json:"type"`
		} `json:"stagesSummary"`
	} `json:"summary"`
	Type       *string `json:"type"`
	UpdateTime *string `json:"updateTime"`
}
type StepCounts struct {
	Count    *json.Number `json:"count"`
	Interval struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
}
type StepCountsAggregates struct {
	CountSum *json.Number `json:"countSum"`
}
type SwimLengths struct {
	Interval struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
	StrokeCount    *json.Number `json:"strokeCount"`
	SwimStrokeType *string      `json:"swimStrokeType"`
}
type SwimLengthsAggregates struct {
	StrokeCountSum *json.Number `json:"strokeCountSum"`
}
type HeartRateZoneDurations struct {
	HeartRateZoneType *string `json:"heartRateZoneType"`
	Interval          struct {
		CivilEndTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilEndTime"`
		CivilStartTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilStartTime"`
		EndTime        *string `json:"endTime"`
		EndUtcOffset   *string `json:"endUtcOffset"`
		StartTime      *string `json:"startTime"`
		StartUtcOffset *string `json:"startUtcOffset"`
	} `json:"interval"`
}
type HeartRateZoneDurationsAggregates struct {
	TimeInHeartRateZones []struct {
		Duration      *string `json:"duration"`
		HeartRateZone *string `json:"heartRateZone"`
	} `json:"timeInHeartRateZones"`
}
type TotalEnergyExpenditureAggregates struct {
	KcalSum *decimal.Decimal `json:"kcalSum"`
}
type Vo2MaxMeasurements struct {
	MeasurementMethod *string `json:"measurementMethod"`
	SampleTime        struct {
		CivilTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilTime"`
		PhysicalTime *string `json:"physicalTime"`
		UtcOffset    *string `json:"utcOffset"`
	} `json:"sampleTime"`
	Vo2Max *decimal.Decimal `json:"vo2Max"`
}
type WeightMeasurements struct {
	Notes      *string `json:"notes"`
	SampleTime struct {
		CivilTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilTime"`
		PhysicalTime *string `json:"physicalTime"`
		UtcOffset    *string `json:"utcOffset"`
	} `json:"sampleTime"`
	WeightGrams *decimal.Decimal `json:"weightGrams"`
}
type WeightMeasurementsAggregates struct {
	WeightGramsAvg *decimal.Decimal `json:"weightGramsAvg"`
}
type GoogleProfile struct {
	Age                       *int32 `json:"age"`
	AutoRunningStrideLengthMm *int32 `json:"autoRunningStrideLengthMm"`
	AutoWalkingStrideLengthMm *int32 `json:"autoWalkingStrideLengthMm"`
	MembershipStartDate       struct {
		Day   *int32 `json:"day"`
		Month *int32 `json:"month"`
		Year  *int32 `json:"year"`
	} `json:"membershipStartDate"`
	Name                                *string `json:"name"`
	UserConfiguredRunningStrideLengthMm *int32  `json:"userConfiguredRunningStrideLengthMm"`
	UserConfiguredWalkingStrideLengthMm *int32  `json:"userConfiguredWalkingStrideLengthMm"`
}
type GoogleIdentity struct {
	HealthUserId *string `json:"healthUserId"`
	LegacyUserId *string `json:"legacyUserId"`
	Name         *string `json:"name"`
}
type GoogleSettings struct {
	AutoStrideEnabled       *bool   `json:"autoStrideEnabled"`
	DistanceUnit            *string `json:"distanceUnit"`
	FoodLanguageCode        *string `json:"foodLanguageCode"`
	GlucoseUnit             *string `json:"glucoseUnit"`
	HeightUnit              *string `json:"heightUnit"`
	LanguageLocale          *string `json:"languageLocale"`
	Name                    *string `json:"name"`
	StrideLengthRunningType *string `json:"strideLengthRunningType"`
	StrideLengthWalkingType *string `json:"strideLengthWalkingType"`
	SwimUnit                *string `json:"swimUnit"`
	TemperatureUnit         *string `json:"temperatureUnit"`
	TimeZone                *string `json:"timeZone"`
	UtcOffset               *string `json:"utcOffset"`
	WaterUnit               *string `json:"waterUnit"`
	WeightUnit              *string `json:"weightUnit"`
}
type GooglePairedDevice struct {
	BatteryLevel  *int32    `json:"batteryLevel"`
	BatteryStatus *string   `json:"batteryStatus"`
	DeviceType    *string   `json:"deviceType"`
	DeviceVersion *string   `json:"deviceVersion"`
	Features      []*string `json:"features"`
	LastSyncTime  *string   `json:"lastSyncTime"`
	MacAddress    *string   `json:"macAddress"`
	Name          *string   `json:"name"`
}
type GoogleIrnProfile struct {
	EnrollmentStatus *bool   `json:"enrollmentStatus"`
	Name             *string `json:"name"`
	OnboardingStatus *bool   `json:"onboardingStatus"`
	UpdateTime       *string `json:"updateTime"`
}
type GoogleDataSource struct {
	Application struct {
		GoogleWebClientId *string `json:"googleWebClientId"`
		PackageName       *string `json:"packageName"`
		WebClientId       *string `json:"webClientId"`
	} `json:"application"`
	Device struct {
		DisplayName  *string `json:"displayName"`
		FormFactor   *string `json:"formFactor"`
		Manufacturer *string `json:"manufacturer"`
	} `json:"device"`
	Platform        *string `json:"platform"`
	RecordingMethod *string `json:"recordingMethod"`
}
type HeartRateVariabilityPersonalRanges struct {
	AverageHeartRateVariabilityMillisecondsMax *decimal.Decimal `json:"averageHeartRateVariabilityMillisecondsMax"`
	AverageHeartRateVariabilityMillisecondsMin *decimal.Decimal `json:"averageHeartRateVariabilityMillisecondsMin"`
}
type RestingHeartRatePersonalRanges struct {
	BeatsPerMinuteMax *decimal.Decimal `json:"beatsPerMinuteMax"`
	BeatsPerMinuteMin *decimal.Decimal `json:"beatsPerMinuteMin"`
}
type SkinTemperatureSamples struct {
	SampleTime struct {
		CivilTime struct {
			Date struct {
				Day   *int32 `json:"day"`
				Month *int32 `json:"month"`
				Year  *int32 `json:"year"`
			} `json:"date"`
			Time struct {
				Hours   *int32 `json:"hours"`
				Minutes *int32 `json:"minutes"`
				Nanos   *int32 `json:"nanos"`
				Seconds *int32 `json:"seconds"`
			} `json:"time"`
		} `json:"civilTime"`
		PhysicalTime *string `json:"physicalTime"`
		UtcOffset    *string `json:"utcOffset"`
	} `json:"sampleTime"`
	SensorData []struct {
		Metadata struct {
			MeasurementLocation *string `json:"measurementLocation"`
			MeasurementState    *string `json:"measurementState"`
			SensorType          *string `json:"sensorType"`
		} `json:"metadata"`
		TemperatureCelsius *decimal.Decimal `json:"temperatureCelsius"`
	} `json:"sensorData"`
}

var Catalog = []Entry{{"active-energy-burned", "activeEnergyBurned", "I", "L R A", "v4", "active_energy_expenditures", "active_energy_expenditures_aggregates"}, {"active-minutes", "activeMinutes", "I", "L R A", "v4", "active_minutes", "active_minutes_aggregates"}, {"active-zone-minutes", "activeZoneMinutes", "I", "L R A", "v4", "active_zone_minutes", "active_zone_minutes_aggregates"}, {"activity-level", "activityLevel", "I", "L R", "v4", "activity_levels", ""}, {"altitude", "altitude", "I", "L R A", "v4", "elevation_changes", "elevation_changes_aggregates"}, {"blood-glucose", "bloodGlucose", "S", "L G R A", "v4", "blood_glucose_measurements", "blood_glucose_measurements_aggregates"}, {"body-fat", "bodyFat", "S", "L G R A", "v4", "body_fat_measurements", "body_fat_measurements_aggregates"}, {"calories-in-heart-rate-zone", "caloriesInHeartRateZone", "I", "A", "v4", "heart_rate_zone_energy_aggregates", "heart_rate_zone_energy_aggregates"}, {"core-body-temperature", "coreBodyTemperature", "S", "L G R A", "v4", "body_temperature_measurements", "body_temperature_measurements_aggregates"}, {"daily-heart-rate-variability", "dailyHeartRateVariability", "D", "L R", "v4", "daily_heart_rate_variability", ""}, {"daily-heart-rate-zones", "dailyHeartRateZones", "D", "L R", "v4", "daily_heart_rate_zone_sets", ""}, {"daily-oxygen-saturation", "dailyOxygenSaturation", "D", "L R", "v4", "daily_oxygen_saturation", ""}, {"daily-respiratory-rate", "dailyRespiratoryRate", "D", "L R", "v4", "daily_respiratory_rates", ""}, {"daily-resting-heart-rate", "dailyRestingHeartRate", "D", "L R", "v4", "daily_resting_heart_rates", ""}, {"daily-sleep-temperature-derivations", "dailySleepTemperatureDerivations", "D", "L R", "v4", "daily_sleep_temperatures", ""}, {"daily-vo2-max", "dailyVo2Max", "D", "L R", "v4", "daily_vo2_max", ""}, {"distance", "distance", "I", "L R A", "v4", "distances", "distances_aggregates"}, {"electrocardiogram", "electrocardiogram", "E", "L", "v4", "electrocardiograms", ""}, {"exercise", "exercise", "E", "L G R", "v4", "workouts", ""}, {"floors", "floors", "I", "R A", "v4", "floors_climbed", "floors_climbed_aggregates"}, {"food", "food", "C", "L G", "v4", "foods", ""}, {"food-measurement-unit", "foodMeasurementUnit", "C", "L G", "v4", "food_measurement_units", ""}, {"heart-rate", "heartRate", "S", "L R A", "v4", "heart_rates", "heart_rates_aggregates"}, {"heart-rate-variability", "heartRateVariability", "S", "L R", "v4", "heart_rate_variability", ""}, {"height", "height", "S", "L G R", "v4", "height_measurements", ""}, {"hydration-log", "hydrationLog", "E", "L G R A", "v4", "hydration_logs", "hydration_logs_aggregates"}, {"irregular-rhythm-notification", "irregularRhythmNotification", "E", "L", "v4", "irregular_rhythm_notifications", ""}, {"nutrition-log", "nutritionLog", "E", "L G R A", "v4", "nutrition_logs", "nutrition_logs_aggregates"}, {"oxygen-saturation", "oxygenSaturation", "S", "L R", "v4", "oxygen_saturation_measurements", ""}, {"respiratory-rate-sleep-summary", "respiratoryRateSleepSummary", "S", "L R", "v4", "sleep_respiratory_rate_summaries", ""}, {"run-vo2-max", "runVo2Max", "S", "L R A", "v4", "running_vo2_max", "running_vo2_max_aggregates"}, {"sedentary-period", "sedentaryPeriod", "I", "L R A", "v4", "sedentary_periods", "sedentary_periods_aggregates"}, {"sleep", "sleep", "E", "L G R", "v4", "sleep_sessions", ""}, {"steps", "steps", "I", "L R A", "v4", "step_counts", "step_counts_aggregates"}, {"swim-lengths-data", "swimLengthsData", "I", "L R A", "v4", "swim_lengths", "swim_lengths_aggregates"}, {"time-in-heart-rate-zone", "timeInHeartRateZone", "I", "L R A", "v4", "heart_rate_zone_durations", "heart_rate_zone_durations_aggregates"}, {"total-calories", "totalCalories", "I", "A", "v4", "total_energy_expenditure_aggregates", "total_energy_expenditure_aggregates"}, {"vo2-max", "vo2Max", "S", "L R", "v4", "vo2_max_measurements", ""}, {"weight", "weight", "S", "L G R A", "v4", "weight_measurements", "weight_measurements_aggregates"}, {"heart-rate-variability-personal-range", "heartRateVariabilityPersonalRange", "D", "C", "v4", "", "heart_rate_variability_personal_ranges"}, {"resting-heart-rate-personal-range", "restingHeartRatePersonalRange", "D", "C", "v4", "", "resting_heart_rate_personal_ranges"}, {"skin-temperature-sensors", "skinTemperatureSensors", "S", "L", "v4beta", "skin_temperature_samples", ""}}

func Decode(table string, raw json.RawMessage) error {
	var target any
	switch table {
	case "active_energy_expenditures":
		target = new(ActiveEnergyExpenditures)
	case "active_energy_expenditures_aggregates":
		target = new(ActiveEnergyExpendituresAggregates)
	case "active_minutes":
		target = new(ActiveMinutes)
	case "active_minutes_aggregates":
		target = new(ActiveMinutesAggregates)
	case "active_zone_minutes":
		target = new(ActiveZoneMinutes)
	case "active_zone_minutes_aggregates":
		target = new(ActiveZoneMinutesAggregates)
	case "activity_levels":
		target = new(ActivityLevels)
	case "elevation_changes":
		target = new(ElevationChanges)
	case "elevation_changes_aggregates":
		target = new(ElevationChangesAggregates)
	case "blood_glucose_measurements":
		target = new(BloodGlucoseMeasurements)
	case "blood_glucose_measurements_aggregates":
		target = new(BloodGlucoseMeasurementsAggregates)
	case "body_fat_measurements":
		target = new(BodyFatMeasurements)
	case "body_fat_measurements_aggregates":
		target = new(BodyFatMeasurementsAggregates)
	case "heart_rate_zone_energy_aggregates":
		target = new(HeartRateZoneEnergyAggregates)
	case "body_temperature_measurements":
		target = new(BodyTemperatureMeasurements)
	case "body_temperature_measurements_aggregates":
		target = new(BodyTemperatureMeasurementsAggregates)
	case "daily_heart_rate_variability":
		target = new(DailyHeartRateVariability)
	case "daily_heart_rate_zone_sets":
		target = new(DailyHeartRateZoneSets)
	case "daily_oxygen_saturation":
		target = new(DailyOxygenSaturation)
	case "daily_respiratory_rates":
		target = new(DailyRespiratoryRates)
	case "daily_resting_heart_rates":
		target = new(DailyRestingHeartRates)
	case "daily_sleep_temperatures":
		target = new(DailySleepTemperatures)
	case "daily_vo2_max":
		target = new(DailyVo2Max)
	case "distances":
		target = new(Distances)
	case "distances_aggregates":
		target = new(DistancesAggregates)
	case "electrocardiograms":
		target = new(Electrocardiograms)
	case "workouts":
		target = new(Workouts)
	case "floors_climbed":
		target = new(FloorsClimbed)
	case "floors_climbed_aggregates":
		target = new(FloorsClimbedAggregates)
	case "foods":
		target = new(Foods)
	case "food_measurement_units":
		target = new(FoodMeasurementUnits)
	case "heart_rates":
		target = new(HeartRates)
	case "heart_rates_aggregates":
		target = new(HeartRatesAggregates)
	case "heart_rate_variability":
		target = new(HeartRateVariability)
	case "height_measurements":
		target = new(HeightMeasurements)
	case "hydration_logs":
		target = new(HydrationLogs)
	case "hydration_logs_aggregates":
		target = new(HydrationLogsAggregates)
	case "irregular_rhythm_notifications":
		target = new(IrregularRhythmNotifications)
	case "nutrition_logs":
		target = new(NutritionLogs)
	case "nutrition_logs_aggregates":
		target = new(NutritionLogsAggregates)
	case "oxygen_saturation_measurements":
		target = new(OxygenSaturationMeasurements)
	case "sleep_respiratory_rate_summaries":
		target = new(SleepRespiratoryRateSummaries)
	case "running_vo2_max":
		target = new(RunningVo2Max)
	case "running_vo2_max_aggregates":
		target = new(RunningVo2MaxAggregates)
	case "sedentary_periods":
		target = new(SedentaryPeriods)
	case "sedentary_periods_aggregates":
		target = new(SedentaryPeriodsAggregates)
	case "sleep_sessions":
		target = new(SleepSessions)
	case "step_counts":
		target = new(StepCounts)
	case "step_counts_aggregates":
		target = new(StepCountsAggregates)
	case "swim_lengths":
		target = new(SwimLengths)
	case "swim_lengths_aggregates":
		target = new(SwimLengthsAggregates)
	case "heart_rate_zone_durations":
		target = new(HeartRateZoneDurations)
	case "heart_rate_zone_durations_aggregates":
		target = new(HeartRateZoneDurationsAggregates)
	case "total_energy_expenditure_aggregates":
		target = new(TotalEnergyExpenditureAggregates)
	case "vo2_max_measurements":
		target = new(Vo2MaxMeasurements)
	case "weight_measurements":
		target = new(WeightMeasurements)
	case "weight_measurements_aggregates":
		target = new(WeightMeasurementsAggregates)
	case "google_profile":
		target = new(GoogleProfile)
	case "google_identity":
		target = new(GoogleIdentity)
	case "google_settings":
		target = new(GoogleSettings)
	case "google_paired_device":
		target = new(GooglePairedDevice)
	case "google_irn_profile":
		target = new(GoogleIrnProfile)
	case "google_data_source":
		target = new(GoogleDataSource)
	case "heart_rate_variability_personal_ranges":
		target = new(HeartRateVariabilityPersonalRanges)
	case "resting_heart_rate_personal_ranges":
		target = new(RestingHeartRatePersonalRanges)
	case "skin_temperature_samples":
		target = new(SkinTemperatureSamples)
	default:
		return errors.New("unknown kind")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(target)
}
