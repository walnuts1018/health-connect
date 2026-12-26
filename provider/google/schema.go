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

func Projection(table string, raw json.RawMessage) ([]string, error) {
	var target any
	var queries []string
	switch table {
	case "active_energy_expenditures":
		target = new(ActiveEnergyExpenditures)
		queries = []string{`INSERT INTO health.active_energy_expenditures (record_id,"interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns","kcal") SELECT $1,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{kcal}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "active_energy_expenditures_aggregates":
		target = new(ActiveEnergyExpendituresAggregates)
		queries = []string{`INSERT INTO health.active_energy_expenditures_aggregates (record_id,"kcal_sum") SELECT $1,((x0.v #>> '{kcalSum}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "active_minutes":
		target = new(ActiveMinutes)
		queries = []string{`INSERT INTO health.active_minutes (record_id,"interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns") SELECT $1,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.active_minutes_active_minutes_by_activity_level (record_id,ord0,"active_minutes","activity_level") SELECT $1,x1.i-1,((x1.v #>> '{activeMinutes}'))::bigint,((x1.v #>> '{activityLevel}'))::text FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{activeMinutesByActivityLevel}','null'::jsonb)) WITH ORDINALITY x1(v,i)`}
	case "active_minutes_aggregates":
		target = new(ActiveMinutesAggregates)
		queries = []string{`INSERT INTO health.active_minutes_aggregates (record_id) SELECT $1 FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.active_minutes_aggregates_active_minutes_rollup_by_a_34050c1c6 (record_id,ord0,"active_minutes_sum","activity_level") SELECT $1,x1.i-1,((x1.v #>> '{activeMinutesSum}'))::bigint,((x1.v #>> '{activityLevel}'))::text FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{activeMinutesRollupByActivityLevel}','null'::jsonb)) WITH ORDINALITY x1(v,i)`}
	case "active_zone_minutes":
		target = new(ActiveZoneMinutes)
		queries = []string{`INSERT INTO health.active_zone_minutes (record_id,"active_zone_minutes","heart_rate_zone","interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns") SELECT $1,((x0.v #>> '{activeZoneMinutes}'))::bigint,((x0.v #>> '{heartRateZone}'))::text,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "active_zone_minutes_aggregates":
		target = new(ActiveZoneMinutesAggregates)
		queries = []string{`INSERT INTO health.active_zone_minutes_aggregates (record_id,"sum_in_cardio_heart_zone","sum_in_fat_burn_heart_zone","sum_in_peak_heart_zone") SELECT $1,((x0.v #>> '{sumInCardioHeartZone}'))::bigint,((x0.v #>> '{sumInFatBurnHeartZone}'))::bigint,((x0.v #>> '{sumInPeakHeartZone}'))::bigint FROM (SELECT $2::jsonb AS v) x0`}
	case "activity_levels":
		target = new(ActivityLevels)
		queries = []string{`INSERT INTO health.activity_levels (record_id,"activity_level_type","interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns") SELECT $1,((x0.v #>> '{activityLevelType}'))::text,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "elevation_changes":
		target = new(ElevationChanges)
		queries = []string{`INSERT INTO health.elevation_changes (record_id,"gain_millimeters","interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns") SELECT $1,((x0.v #>> '{gainMillimeters}'))::bigint,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "elevation_changes_aggregates":
		target = new(ElevationChangesAggregates)
		queries = []string{`INSERT INTO health.elevation_changes_aggregates (record_id,"gain_millimeters_sum") SELECT $1,((x0.v #>> '{gainMillimetersSum}'))::bigint FROM (SELECT $2::jsonb AS v) x0`}
	case "blood_glucose_measurements":
		target = new(BloodGlucoseMeasurements)
		queries = []string{`INSERT INTO health.blood_glucose_measurements (record_id,"blood_glucose_milligrams_per_deciliter","meal_type","measurement_source","measurement_timing","notes","sample_time_civil_time_date_day","sample_time_civil_time_date_month","sample_time_civil_time_date_year","sample_time_civil_time_time_hours","sample_time_civil_time_time_minutes","sample_time_civil_time_time_nanos","sample_time_civil_time_time_seconds","sample_time_physical_time_ns","sample_time_physical_time","sample_time_utc_offset_ns","specimen") SELECT $1,((x0.v #>> '{bloodGlucoseMilligramsPerDeciliter}'))::numeric,((x0.v #>> '{mealType}'))::text,((x0.v #>> '{measurementSource}'))::text,((x0.v #>> '{measurementTiming}'))::text,((x0.v #>> '{notes}'))::text,((x0.v #>> '{sampleTime,civilTime,date,day}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,month}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,year}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,hours}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,minutes}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,nanos}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{sampleTime,physicalTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{sampleTime,physicalTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{sampleTime,physicalTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{sampleTime,utcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{specimen}'))::text FROM (SELECT $2::jsonb AS v) x0`}
	case "blood_glucose_measurements_aggregates":
		target = new(BloodGlucoseMeasurementsAggregates)
		queries = []string{`INSERT INTO health.blood_glucose_measurements_aggregates (record_id,"blood_glucose_milligrams_per_deciliter_avg") SELECT $1,((x0.v #>> '{bloodGlucoseMilligramsPerDeciliterAvg}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "body_fat_measurements":
		target = new(BodyFatMeasurements)
		queries = []string{`INSERT INTO health.body_fat_measurements (record_id,"percentage","sample_time_civil_time_date_day","sample_time_civil_time_date_month","sample_time_civil_time_date_year","sample_time_civil_time_time_hours","sample_time_civil_time_time_minutes","sample_time_civil_time_time_nanos","sample_time_civil_time_time_seconds","sample_time_physical_time_ns","sample_time_physical_time","sample_time_utc_offset_ns") SELECT $1,((x0.v #>> '{percentage}'))::numeric,((x0.v #>> '{sampleTime,civilTime,date,day}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,month}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,year}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,hours}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,minutes}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,nanos}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{sampleTime,physicalTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{sampleTime,physicalTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{sampleTime,physicalTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{sampleTime,utcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "body_fat_measurements_aggregates":
		target = new(BodyFatMeasurementsAggregates)
		queries = []string{`INSERT INTO health.body_fat_measurements_aggregates (record_id,"body_fat_percentage_avg") SELECT $1,((x0.v #>> '{bodyFatPercentageAvg}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "heart_rate_zone_energy_aggregates":
		target = new(HeartRateZoneEnergyAggregates)
		queries = []string{`INSERT INTO health.heart_rate_zone_energy_aggregates (record_id) SELECT $1 FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.heart_rate_zone_energy_aggregates_calories_in_heart_rate_zones (record_id,ord0,"heart_rate_zone","kcal") SELECT $1,x1.i-1,((x1.v #>> '{heartRateZone}'))::text,((x1.v #>> '{kcal}'))::numeric FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{caloriesInHeartRateZones}','null'::jsonb)) WITH ORDINALITY x1(v,i)`}
	case "body_temperature_measurements":
		target = new(BodyTemperatureMeasurements)
		queries = []string{`INSERT INTO health.body_temperature_measurements (record_id,"id","measurement_location","sample_time_civil_time_date_day","sample_time_civil_time_date_month","sample_time_civil_time_date_year","sample_time_civil_time_time_hours","sample_time_civil_time_time_minutes","sample_time_civil_time_time_nanos","sample_time_civil_time_time_seconds","sample_time_physical_time_ns","sample_time_physical_time","sample_time_utc_offset_ns","temperature_celsius") SELECT $1,((x0.v #>> '{id}'))::text,((x0.v #>> '{measurementLocation}'))::text,((x0.v #>> '{sampleTime,civilTime,date,day}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,month}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,year}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,hours}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,minutes}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,nanos}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{sampleTime,physicalTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{sampleTime,physicalTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{sampleTime,physicalTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{sampleTime,utcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{temperatureCelsius}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "body_temperature_measurements_aggregates":
		target = new(BodyTemperatureMeasurementsAggregates)
		queries = []string{`INSERT INTO health.body_temperature_measurements_aggregates (record_id,"temperature_celsius_avg","temperature_celsius_max","temperature_celsius_min") SELECT $1,((x0.v #>> '{temperatureCelsiusAvg}'))::numeric,((x0.v #>> '{temperatureCelsiusMax}'))::numeric,((x0.v #>> '{temperatureCelsiusMin}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "daily_heart_rate_variability":
		target = new(DailyHeartRateVariability)
		queries = []string{`INSERT INTO health.daily_heart_rate_variability (record_id,"average_heart_rate_variability_milliseconds","date_day","date_month","date_year","deep_sleep_root_mean_square_of_successive_difference_298f5964c","entropy","non_rem_heart_rate_beats_per_minute") SELECT $1,((x0.v #>> '{averageHeartRateVariabilityMilliseconds}'))::numeric,((x0.v #>> '{date,day}'))::integer,((x0.v #>> '{date,month}'))::integer,((x0.v #>> '{date,year}'))::integer,((x0.v #>> '{deepSleepRootMeanSquareOfSuccessiveDifferencesMilliseconds}'))::numeric,((x0.v #>> '{entropy}'))::numeric,((x0.v #>> '{nonRemHeartRateBeatsPerMinute}'))::bigint FROM (SELECT $2::jsonb AS v) x0`}
	case "daily_heart_rate_zone_sets":
		target = new(DailyHeartRateZoneSets)
		queries = []string{`INSERT INTO health.daily_heart_rate_zone_sets (record_id,"date_day","date_month","date_year") SELECT $1,((x0.v #>> '{date,day}'))::integer,((x0.v #>> '{date,month}'))::integer,((x0.v #>> '{date,year}'))::integer FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.daily_heart_rate_zone_sets_heart_rate_zones (record_id,ord0,"heart_rate_zone_type","max_beats_per_minute","min_beats_per_minute") SELECT $1,x1.i-1,((x1.v #>> '{heartRateZoneType}'))::text,((x1.v #>> '{maxBeatsPerMinute}'))::bigint,((x1.v #>> '{minBeatsPerMinute}'))::bigint FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{heartRateZones}','null'::jsonb)) WITH ORDINALITY x1(v,i)`}
	case "daily_oxygen_saturation":
		target = new(DailyOxygenSaturation)
		queries = []string{`INSERT INTO health.daily_oxygen_saturation (record_id,"average_percentage","date_day","date_month","date_year","lower_bound_percentage","standard_deviation_percentage","upper_bound_percentage") SELECT $1,((x0.v #>> '{averagePercentage}'))::numeric,((x0.v #>> '{date,day}'))::integer,((x0.v #>> '{date,month}'))::integer,((x0.v #>> '{date,year}'))::integer,((x0.v #>> '{lowerBoundPercentage}'))::numeric,((x0.v #>> '{standardDeviationPercentage}'))::numeric,((x0.v #>> '{upperBoundPercentage}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "daily_respiratory_rates":
		target = new(DailyRespiratoryRates)
		queries = []string{`INSERT INTO health.daily_respiratory_rates (record_id,"breaths_per_minute","date_day","date_month","date_year") SELECT $1,((x0.v #>> '{breathsPerMinute}'))::numeric,((x0.v #>> '{date,day}'))::integer,((x0.v #>> '{date,month}'))::integer,((x0.v #>> '{date,year}'))::integer FROM (SELECT $2::jsonb AS v) x0`}
	case "daily_resting_heart_rates":
		target = new(DailyRestingHeartRates)
		queries = []string{`INSERT INTO health.daily_resting_heart_rates (record_id,"beats_per_minute","daily_resting_heart_rate_metadata_calculation_method","date_day","date_month","date_year") SELECT $1,((x0.v #>> '{beatsPerMinute}'))::bigint,((x0.v #>> '{dailyRestingHeartRateMetadata,calculationMethod}'))::text,((x0.v #>> '{date,day}'))::integer,((x0.v #>> '{date,month}'))::integer,((x0.v #>> '{date,year}'))::integer FROM (SELECT $2::jsonb AS v) x0`}
	case "daily_sleep_temperatures":
		target = new(DailySleepTemperatures)
		queries = []string{`INSERT INTO health.daily_sleep_temperatures (record_id,"baseline_temperature_celsius","date_day","date_month","date_year","nightly_temperature_celsius","relative_nightly_stddev30d_celsius") SELECT $1,((x0.v #>> '{baselineTemperatureCelsius}'))::numeric,((x0.v #>> '{date,day}'))::integer,((x0.v #>> '{date,month}'))::integer,((x0.v #>> '{date,year}'))::integer,((x0.v #>> '{nightlyTemperatureCelsius}'))::numeric,((x0.v #>> '{relativeNightlyStddev30dCelsius}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "daily_vo2_max":
		target = new(DailyVo2Max)
		queries = []string{`INSERT INTO health.daily_vo2_max (record_id,"cardio_fitness_level","date_day","date_month","date_year","estimated","vo2_max","vo2_max_covariance") SELECT $1,((x0.v #>> '{cardioFitnessLevel}'))::text,((x0.v #>> '{date,day}'))::integer,((x0.v #>> '{date,month}'))::integer,((x0.v #>> '{date,year}'))::integer,((x0.v #>> '{estimated}'))::boolean,((x0.v #>> '{vo2Max}'))::numeric,((x0.v #>> '{vo2MaxCovariance}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "distances":
		target = new(Distances)
		queries = []string{`INSERT INTO health.distances (record_id,"interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns","meters") SELECT $1,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{millimeters}')::numeric/1000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "distances_aggregates":
		target = new(DistancesAggregates)
		queries = []string{`INSERT INTO health.distances_aggregates (record_id,"millimeters_sum") SELECT $1,((x0.v #>> '{millimetersSum}'))::bigint FROM (SELECT $2::jsonb AS v) x0`}
	case "electrocardiograms":
		target = new(Electrocardiograms)
		queries = []string{`INSERT INTO health.electrocardiograms (record_id,"beats_per_minute_avg","interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns","lead_number","medical_device_info_algorithm_version","medical_device_info_device_model","medical_device_info_feature_version","medical_device_info_firmware_version","medical_device_info_service_version","millivolts_scaling_factor","result_classification","sampling_frequency_hertz") SELECT $1,((x0.v #>> '{beatsPerMinuteAvg}'))::bigint,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{leadNumber}'))::integer,((x0.v #>> '{medicalDeviceInfo,algorithmVersion}'))::text,((x0.v #>> '{medicalDeviceInfo,deviceModel}'))::text,((x0.v #>> '{medicalDeviceInfo,featureVersion}'))::text,((x0.v #>> '{medicalDeviceInfo,firmwareVersion}'))::text,((x0.v #>> '{medicalDeviceInfo,serviceVersion}'))::text,((x0.v #>> '{millivoltsScalingFactor}'))::integer,((x0.v #>> '{resultClassification}'))::text,((x0.v #>> '{samplingFrequencyHertz}'))::integer FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.electrocardiograms_waveform_samples (record_id,ord0,"value") SELECT $1,x1.i-1,((x1.v #>> '{}'))::integer FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{waveformSamples}','null'::jsonb)) WITH ORDINALITY x1(v,i)`}
	case "workouts":
		target = new(Workouts)
		queries = []string{`INSERT INTO health.workouts (record_id,"active_duration_ns","create_time_ns","create_time","display_name","exercise_metadata_has_gps","exercise_metadata_pool_length_millimeters","exercise_type","interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns","metrics_summary_active_zone_minutes","metrics_summary_average_heart_rate_beats_per_minute","metrics_summary_average_pace_seconds_per_meter","metrics_summary_average_speed_millimeters_per_second","metrics_summary_calories_kcal","metrics_summary_distance_millimeters","metrics_summary_elevation_gain_millimeters","metrics_summary_heart_rate_zone_durations_light_time_ns","metrics_summary_heart_rate_zone_durations_moderate_time_ns","metrics_summary_heart_rate_zone_durations_peak_time_ns","metrics_summary_heart_rate_zone_durations_vigorous_time_ns","metrics_summary_mobility_metrics_avg_cadence_steps_per_minute","metrics_summary_mobility_metrics_avg_ground_contact__dba245136","metrics_summary_mobility_metrics_avg_stride_length_millimeters","metrics_summary_mobility_metrics_avg_vertical_oscill_3a66ee1ab","metrics_summary_mobility_metrics_avg_vertical_ratio","metrics_summary_run_vo2_max","metrics_summary_steps","metrics_summary_total_swim_lengths","notes","update_time_ns","update_time") SELECT $1,(trim(trailing 's' from (x0.v #>> '{activeDuration}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{createTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{createTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{createTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,((x0.v #>> '{displayName}'))::text,((x0.v #>> '{exerciseMetadata,hasGps}'))::boolean,((x0.v #>> '{exerciseMetadata,poolLengthMillimeters}'))::bigint,((x0.v #>> '{exerciseType}'))::text,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{metricsSummary,activeZoneMinutes}'))::bigint,((x0.v #>> '{metricsSummary,averageHeartRateBeatsPerMinute}'))::bigint,((x0.v #>> '{metricsSummary,averagePaceSecondsPerMeter}'))::numeric,((x0.v #>> '{metricsSummary,averageSpeedMillimetersPerSecond}'))::numeric,((x0.v #>> '{metricsSummary,caloriesKcal}'))::numeric,((x0.v #>> '{metricsSummary,distanceMillimeters}'))::numeric,((x0.v #>> '{metricsSummary,elevationGainMillimeters}'))::numeric,(trim(trailing 's' from (x0.v #>> '{metricsSummary,heartRateZoneDurations,lightTime}'))::numeric*1000000000)::numeric,(trim(trailing 's' from (x0.v #>> '{metricsSummary,heartRateZoneDurations,moderateTime}'))::numeric*1000000000)::numeric,(trim(trailing 's' from (x0.v #>> '{metricsSummary,heartRateZoneDurations,peakTime}'))::numeric*1000000000)::numeric,(trim(trailing 's' from (x0.v #>> '{metricsSummary,heartRateZoneDurations,vigorousTime}'))::numeric*1000000000)::numeric,((x0.v #>> '{metricsSummary,mobilityMetrics,avgCadenceStepsPerMinute}'))::numeric,(trim(trailing 's' from (x0.v #>> '{metricsSummary,mobilityMetrics,avgGroundContactTimeDuration}'))::numeric*1000000000)::numeric,((x0.v #>> '{metricsSummary,mobilityMetrics,avgStrideLengthMillimeters}'))::bigint,((x0.v #>> '{metricsSummary,mobilityMetrics,avgVerticalOscillationMillimeters}'))::bigint,((x0.v #>> '{metricsSummary,mobilityMetrics,avgVerticalRatio}'))::numeric,((x0.v #>> '{metricsSummary,runVo2Max}'))::numeric,((x0.v #>> '{metricsSummary,steps}'))::bigint,((x0.v #>> '{metricsSummary,totalSwimLengths}'))::numeric,((x0.v #>> '{notes}'))::text,CASE WHEN (x0.v #>> '{updateTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{updateTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{updateTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.workouts_exercise_events (record_id,ord0,"event_time_ns","event_time","event_utc_offset_ns","exercise_event_type") SELECT $1,x1.i-1,CASE WHEN (x1.v #>> '{eventTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{eventTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{eventTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x1.v #>> '{eventUtcOffset}'))::numeric*1000000000)::numeric,((x1.v #>> '{exerciseEventType}'))::text FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{exerciseEvents}','null'::jsonb)) WITH ORDINALITY x1(v,i)`, `INSERT INTO health.workouts_split_summaries (record_id,ord0,"active_duration_ns","end_time_ns","end_time","end_utc_offset_ns","metrics_summary_active_zone_minutes","metrics_summary_average_heart_rate_beats_per_minute","metrics_summary_average_pace_seconds_per_meter","metrics_summary_average_speed_millimeters_per_second","metrics_summary_calories_kcal","metrics_summary_distance_millimeters","metrics_summary_elevation_gain_millimeters","metrics_summary_heart_rate_zone_durations_light_time_ns","metrics_summary_heart_rate_zone_durations_moderate_time_ns","metrics_summary_heart_rate_zone_durations_peak_time_ns","metrics_summary_heart_rate_zone_durations_vigorous_time_ns","metrics_summary_mobility_metrics_avg_cadence_steps_per_minute","metrics_summary_mobility_metrics_avg_ground_contact__dba245136","metrics_summary_mobility_metrics_avg_stride_length_millimeters","metrics_summary_mobility_metrics_avg_vertical_oscill_3a66ee1ab","metrics_summary_mobility_metrics_avg_vertical_ratio","metrics_summary_run_vo2_max","metrics_summary_steps","metrics_summary_total_swim_lengths","split_type","start_time_ns","start_time","start_utc_offset_ns") SELECT $1,x1.i-1,(trim(trailing 's' from (x1.v #>> '{activeDuration}'))::numeric*1000000000)::numeric,CASE WHEN (x1.v #>> '{endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x1.v #>> '{endUtcOffset}'))::numeric*1000000000)::numeric,((x1.v #>> '{metricsSummary,activeZoneMinutes}'))::bigint,((x1.v #>> '{metricsSummary,averageHeartRateBeatsPerMinute}'))::bigint,((x1.v #>> '{metricsSummary,averagePaceSecondsPerMeter}'))::numeric,((x1.v #>> '{metricsSummary,averageSpeedMillimetersPerSecond}'))::numeric,((x1.v #>> '{metricsSummary,caloriesKcal}'))::numeric,((x1.v #>> '{metricsSummary,distanceMillimeters}'))::numeric,((x1.v #>> '{metricsSummary,elevationGainMillimeters}'))::numeric,(trim(trailing 's' from (x1.v #>> '{metricsSummary,heartRateZoneDurations,lightTime}'))::numeric*1000000000)::numeric,(trim(trailing 's' from (x1.v #>> '{metricsSummary,heartRateZoneDurations,moderateTime}'))::numeric*1000000000)::numeric,(trim(trailing 's' from (x1.v #>> '{metricsSummary,heartRateZoneDurations,peakTime}'))::numeric*1000000000)::numeric,(trim(trailing 's' from (x1.v #>> '{metricsSummary,heartRateZoneDurations,vigorousTime}'))::numeric*1000000000)::numeric,((x1.v #>> '{metricsSummary,mobilityMetrics,avgCadenceStepsPerMinute}'))::numeric,(trim(trailing 's' from (x1.v #>> '{metricsSummary,mobilityMetrics,avgGroundContactTimeDuration}'))::numeric*1000000000)::numeric,((x1.v #>> '{metricsSummary,mobilityMetrics,avgStrideLengthMillimeters}'))::bigint,((x1.v #>> '{metricsSummary,mobilityMetrics,avgVerticalOscillationMillimeters}'))::bigint,((x1.v #>> '{metricsSummary,mobilityMetrics,avgVerticalRatio}'))::numeric,((x1.v #>> '{metricsSummary,runVo2Max}'))::numeric,((x1.v #>> '{metricsSummary,steps}'))::bigint,((x1.v #>> '{metricsSummary,totalSwimLengths}'))::numeric,((x1.v #>> '{splitType}'))::text,CASE WHEN (x1.v #>> '{startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x1.v #>> '{startUtcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{splitSummaries}','null'::jsonb)) WITH ORDINALITY x1(v,i)`, `INSERT INTO health.workouts_splits (record_id,ord0,"active_duration_ns","end_time_ns","end_time","end_utc_offset_ns","metrics_summary_active_zone_minutes","metrics_summary_average_heart_rate_beats_per_minute","metrics_summary_average_pace_seconds_per_meter","metrics_summary_average_speed_millimeters_per_second","metrics_summary_calories_kcal","metrics_summary_distance_millimeters","metrics_summary_elevation_gain_millimeters","metrics_summary_heart_rate_zone_durations_light_time_ns","metrics_summary_heart_rate_zone_durations_moderate_time_ns","metrics_summary_heart_rate_zone_durations_peak_time_ns","metrics_summary_heart_rate_zone_durations_vigorous_time_ns","metrics_summary_mobility_metrics_avg_cadence_steps_per_minute","metrics_summary_mobility_metrics_avg_ground_contact__dba245136","metrics_summary_mobility_metrics_avg_stride_length_millimeters","metrics_summary_mobility_metrics_avg_vertical_oscill_3a66ee1ab","metrics_summary_mobility_metrics_avg_vertical_ratio","metrics_summary_run_vo2_max","metrics_summary_steps","metrics_summary_total_swim_lengths","split_type","start_time_ns","start_time","start_utc_offset_ns") SELECT $1,x1.i-1,(trim(trailing 's' from (x1.v #>> '{activeDuration}'))::numeric*1000000000)::numeric,CASE WHEN (x1.v #>> '{endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x1.v #>> '{endUtcOffset}'))::numeric*1000000000)::numeric,((x1.v #>> '{metricsSummary,activeZoneMinutes}'))::bigint,((x1.v #>> '{metricsSummary,averageHeartRateBeatsPerMinute}'))::bigint,((x1.v #>> '{metricsSummary,averagePaceSecondsPerMeter}'))::numeric,((x1.v #>> '{metricsSummary,averageSpeedMillimetersPerSecond}'))::numeric,((x1.v #>> '{metricsSummary,caloriesKcal}'))::numeric,((x1.v #>> '{metricsSummary,distanceMillimeters}'))::numeric,((x1.v #>> '{metricsSummary,elevationGainMillimeters}'))::numeric,(trim(trailing 's' from (x1.v #>> '{metricsSummary,heartRateZoneDurations,lightTime}'))::numeric*1000000000)::numeric,(trim(trailing 's' from (x1.v #>> '{metricsSummary,heartRateZoneDurations,moderateTime}'))::numeric*1000000000)::numeric,(trim(trailing 's' from (x1.v #>> '{metricsSummary,heartRateZoneDurations,peakTime}'))::numeric*1000000000)::numeric,(trim(trailing 's' from (x1.v #>> '{metricsSummary,heartRateZoneDurations,vigorousTime}'))::numeric*1000000000)::numeric,((x1.v #>> '{metricsSummary,mobilityMetrics,avgCadenceStepsPerMinute}'))::numeric,(trim(trailing 's' from (x1.v #>> '{metricsSummary,mobilityMetrics,avgGroundContactTimeDuration}'))::numeric*1000000000)::numeric,((x1.v #>> '{metricsSummary,mobilityMetrics,avgStrideLengthMillimeters}'))::bigint,((x1.v #>> '{metricsSummary,mobilityMetrics,avgVerticalOscillationMillimeters}'))::bigint,((x1.v #>> '{metricsSummary,mobilityMetrics,avgVerticalRatio}'))::numeric,((x1.v #>> '{metricsSummary,runVo2Max}'))::numeric,((x1.v #>> '{metricsSummary,steps}'))::bigint,((x1.v #>> '{metricsSummary,totalSwimLengths}'))::numeric,((x1.v #>> '{splitType}'))::text,CASE WHEN (x1.v #>> '{startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x1.v #>> '{startUtcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{splits}','null'::jsonb)) WITH ORDINALITY x1(v,i)`}
	case "floors_climbed":
		target = new(FloorsClimbed)
		queries = []string{`INSERT INTO health.floors_climbed (record_id,"count","interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns") SELECT $1,((x0.v #>> '{count}'))::bigint,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "floors_climbed_aggregates":
		target = new(FloorsClimbedAggregates)
		queries = []string{`INSERT INTO health.floors_climbed_aggregates (record_id,"count_sum") SELECT $1,((x0.v #>> '{countSum}'))::bigint FROM (SELECT $2::jsonb AS v) x0`}
	case "foods":
		target = new(Foods)
		queries = []string{`INSERT INTO health.foods (record_id,"access_level","brand","default_serving_amount","default_serving_food_measurement_unit","default_serving_food_measurement_unit_display_name","default_serving_food_measurement_unit_display_name_plural","default_serving_multiplier","description","display_name","energy_avg_kcal","energy_avg_user_provided_unit","energy_from_fat_kcal","energy_from_fat_user_provided_unit","energy_max_kcal","energy_max_user_provided_unit","energy_min_kcal","energy_min_user_provided_unit","language_code","meal_type","total_carbohydrate_grams","total_carbohydrate_user_provided_unit","total_fat_grams","total_fat_user_provided_unit") SELECT $1,((x0.v #>> '{accessLevel}'))::text,((x0.v #>> '{brand}'))::text,((x0.v #>> '{defaultServing,amount}'))::numeric,((x0.v #>> '{defaultServing,foodMeasurementUnit}'))::text,((x0.v #>> '{defaultServing,foodMeasurementUnitDisplayName}'))::text,((x0.v #>> '{defaultServing,foodMeasurementUnitDisplayNamePlural}'))::text,((x0.v #>> '{defaultServing,multiplier}'))::numeric,((x0.v #>> '{description}'))::text,((x0.v #>> '{displayName}'))::text,((x0.v #>> '{energyAvg,kcal}'))::numeric,((x0.v #>> '{energyAvg,userProvidedUnit}'))::text,((x0.v #>> '{energyFromFat,kcal}'))::numeric,((x0.v #>> '{energyFromFat,userProvidedUnit}'))::text,((x0.v #>> '{energyMax,kcal}'))::numeric,((x0.v #>> '{energyMax,userProvidedUnit}'))::text,((x0.v #>> '{energyMin,kcal}'))::numeric,((x0.v #>> '{energyMin,userProvidedUnit}'))::text,((x0.v #>> '{languageCode}'))::text,((x0.v #>> '{mealType}'))::text,((x0.v #>> '{totalCarbohydrate,grams}'))::numeric,((x0.v #>> '{totalCarbohydrate,userProvidedUnit}'))::text,((x0.v #>> '{totalFat,grams}'))::numeric,((x0.v #>> '{totalFat,userProvidedUnit}'))::text FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.foods_nutrients (record_id,ord0,"nutrient","quantity_grams","quantity_user_provided_unit") SELECT $1,x1.i-1,((x1.v #>> '{nutrient}'))::text,((x1.v #>> '{quantity,grams}'))::numeric,((x1.v #>> '{quantity,userProvidedUnit}'))::text FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{nutrients}','null'::jsonb)) WITH ORDINALITY x1(v,i)`, `INSERT INTO health.foods_servings (record_id,ord0,"amount","food_measurement_unit","food_measurement_unit_display_name","food_measurement_unit_display_name_plural","multiplier") SELECT $1,x1.i-1,((x1.v #>> '{amount}'))::numeric,((x1.v #>> '{foodMeasurementUnit}'))::text,((x1.v #>> '{foodMeasurementUnitDisplayName}'))::text,((x1.v #>> '{foodMeasurementUnitDisplayNamePlural}'))::text,((x1.v #>> '{multiplier}'))::numeric FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{servings}','null'::jsonb)) WITH ORDINALITY x1(v,i)`}
	case "food_measurement_units":
		target = new(FoodMeasurementUnits)
		queries = []string{`INSERT INTO health.food_measurement_units (record_id,"display_name","plural_display_name") SELECT $1,((x0.v #>> '{displayName}'))::text,((x0.v #>> '{pluralDisplayName}'))::text FROM (SELECT $2::jsonb AS v) x0`}
	case "heart_rates":
		target = new(HeartRates)
		queries = []string{`INSERT INTO health.heart_rates (record_id,"beats_per_minute","metadata_motion_context","metadata_sensor_location","sample_time_civil_time_date_day","sample_time_civil_time_date_month","sample_time_civil_time_date_year","sample_time_civil_time_time_hours","sample_time_civil_time_time_minutes","sample_time_civil_time_time_nanos","sample_time_civil_time_time_seconds","sample_time_physical_time_ns","sample_time_physical_time","sample_time_utc_offset_ns") SELECT $1,((x0.v #>> '{beatsPerMinute}'))::bigint,((x0.v #>> '{metadata,motionContext}'))::text,((x0.v #>> '{metadata,sensorLocation}'))::text,((x0.v #>> '{sampleTime,civilTime,date,day}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,month}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,year}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,hours}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,minutes}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,nanos}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{sampleTime,physicalTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{sampleTime,physicalTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{sampleTime,physicalTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{sampleTime,utcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "heart_rates_aggregates":
		target = new(HeartRatesAggregates)
		queries = []string{`INSERT INTO health.heart_rates_aggregates (record_id,"beats_per_minute_avg","beats_per_minute_max","beats_per_minute_min") SELECT $1,((x0.v #>> '{beatsPerMinuteAvg}'))::numeric,((x0.v #>> '{beatsPerMinuteMax}'))::numeric,((x0.v #>> '{beatsPerMinuteMin}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "heart_rate_variability":
		target = new(HeartRateVariability)
		queries = []string{`INSERT INTO health.heart_rate_variability (record_id,"metadata_high_frequency_power","metadata_low_frequency_power","root_mean_square_of_successive_differences_milliseconds","sample_time_civil_time_date_day","sample_time_civil_time_date_month","sample_time_civil_time_date_year","sample_time_civil_time_time_hours","sample_time_civil_time_time_minutes","sample_time_civil_time_time_nanos","sample_time_civil_time_time_seconds","sample_time_physical_time_ns","sample_time_physical_time","sample_time_utc_offset_ns","standard_deviation_milliseconds") SELECT $1,((x0.v #>> '{metadata,highFrequencyPower}'))::numeric,((x0.v #>> '{metadata,lowFrequencyPower}'))::numeric,((x0.v #>> '{rootMeanSquareOfSuccessiveDifferencesMilliseconds}'))::numeric,((x0.v #>> '{sampleTime,civilTime,date,day}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,month}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,year}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,hours}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,minutes}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,nanos}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{sampleTime,physicalTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{sampleTime,physicalTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{sampleTime,physicalTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{sampleTime,utcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{standardDeviationMilliseconds}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "height_measurements":
		target = new(HeightMeasurements)
		queries = []string{`INSERT INTO health.height_measurements (record_id,"meters","sample_time_civil_time_date_day","sample_time_civil_time_date_month","sample_time_civil_time_date_year","sample_time_civil_time_time_hours","sample_time_civil_time_time_minutes","sample_time_civil_time_time_nanos","sample_time_civil_time_time_seconds","sample_time_physical_time_ns","sample_time_physical_time","sample_time_utc_offset_ns") SELECT $1,((x0.v #>> '{heightMillimeters}')::numeric/1000)::numeric,((x0.v #>> '{sampleTime,civilTime,date,day}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,month}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,year}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,hours}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,minutes}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,nanos}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{sampleTime,physicalTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{sampleTime,physicalTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{sampleTime,physicalTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{sampleTime,utcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "hydration_logs":
		target = new(HydrationLogs)
		queries = []string{`INSERT INTO health.hydration_logs (record_id,"amount_consumed_milliliters","amount_consumed_user_provided_unit","interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns") SELECT $1,((x0.v #>> '{amountConsumed,milliliters}'))::numeric,((x0.v #>> '{amountConsumed,userProvidedUnit}'))::text,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "hydration_logs_aggregates":
		target = new(HydrationLogsAggregates)
		queries = []string{`INSERT INTO health.hydration_logs_aggregates (record_id,"amount_consumed_milliliters_sum","amount_consumed_user_provided_unit_last") SELECT $1,((x0.v #>> '{amountConsumed,millilitersSum}'))::numeric,((x0.v #>> '{amountConsumed,userProvidedUnitLast}'))::text FROM (SELECT $2::jsonb AS v) x0`}
	case "irregular_rhythm_notifications":
		target = new(IrregularRhythmNotifications)
		queries = []string{`INSERT INTO health.irregular_rhythm_notifications (record_id,"interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns","medical_device_info_algorithm_version","medical_device_info_device_model","medical_device_info_feature_version","medical_device_info_firmware_version","medical_device_info_service_version") SELECT $1,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{medicalDeviceInfo,algorithmVersion}'))::text,((x0.v #>> '{medicalDeviceInfo,deviceModel}'))::text,((x0.v #>> '{medicalDeviceInfo,featureVersion}'))::text,((x0.v #>> '{medicalDeviceInfo,firmwareVersion}'))::text,((x0.v #>> '{medicalDeviceInfo,serviceVersion}'))::text FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.irregular_rhythm_notifications_alert_windows (record_id,ord0,"civil_end_time_date_day","civil_end_time_date_month","civil_end_time_date_year","civil_end_time_time_hours","civil_end_time_time_minutes","civil_end_time_time_nanos","civil_end_time_time_seconds","civil_start_time_date_day","civil_start_time_date_month","civil_start_time_date_year","civil_start_time_time_hours","civil_start_time_time_minutes","civil_start_time_time_nanos","civil_start_time_time_seconds","end_time_ns","end_time","end_utc_offset_ns","positive","start_time_ns","start_time","start_utc_offset_ns") SELECT $1,x1.i-1,((x1.v #>> '{civilEndTime,date,day}'))::integer,((x1.v #>> '{civilEndTime,date,month}'))::integer,((x1.v #>> '{civilEndTime,date,year}'))::integer,((x1.v #>> '{civilEndTime,time,hours}'))::integer,((x1.v #>> '{civilEndTime,time,minutes}'))::integer,((x1.v #>> '{civilEndTime,time,nanos}'))::integer,((x1.v #>> '{civilEndTime,time,seconds}'))::integer,((x1.v #>> '{civilStartTime,date,day}'))::integer,((x1.v #>> '{civilStartTime,date,month}'))::integer,((x1.v #>> '{civilStartTime,date,year}'))::integer,((x1.v #>> '{civilStartTime,time,hours}'))::integer,((x1.v #>> '{civilStartTime,time,minutes}'))::integer,((x1.v #>> '{civilStartTime,time,nanos}'))::integer,((x1.v #>> '{civilStartTime,time,seconds}'))::integer,CASE WHEN (x1.v #>> '{endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x1.v #>> '{endUtcOffset}'))::numeric*1000000000)::numeric,((x1.v #>> '{positive}'))::boolean,CASE WHEN (x1.v #>> '{startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x1.v #>> '{startUtcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{alertWindows}','null'::jsonb)) WITH ORDINALITY x1(v,i)`, `INSERT INTO health.irregular_rhythm_notifications_alert_windows_heart_beats (record_id,ord0,ord1,"beats_per_minute","civil_time_date_day","civil_time_date_month","civil_time_date_year","civil_time_time_hours","civil_time_time_minutes","civil_time_time_nanos","civil_time_time_seconds","physical_time_ns","physical_time","utc_offset_ns") SELECT $1,x1.i-1,x2.i-1,((x2.v #>> '{beatsPerMinute}'))::integer,((x2.v #>> '{civilTime,date,day}'))::integer,((x2.v #>> '{civilTime,date,month}'))::integer,((x2.v #>> '{civilTime,date,year}'))::integer,((x2.v #>> '{civilTime,time,hours}'))::integer,((x2.v #>> '{civilTime,time,minutes}'))::integer,((x2.v #>> '{civilTime,time,nanos}'))::integer,((x2.v #>> '{civilTime,time,seconds}'))::integer,CASE WHEN (x2.v #>> '{physicalTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x2.v #>> '{physicalTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x2.v #>> '{physicalTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x2.v #>> '{utcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{alertWindows}','null'::jsonb)) WITH ORDINALITY x1(v,i) CROSS JOIN LATERAL jsonb_array_elements(nullif(x1.v #> '{heartBeats}','null'::jsonb)) WITH ORDINALITY x2(v,i)`}
	case "nutrition_logs":
		target = new(NutritionLogs)
		queries = []string{`INSERT INTO health.nutrition_logs (record_id,"energy_kcal","energy_user_provided_unit","energy_from_fat_kcal","energy_from_fat_user_provided_unit","food","food_display_name","interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns","meal_type","serving_amount","serving_food_measurement_unit","serving_food_measurement_unit_display_name","total_carbohydrate_grams","total_carbohydrate_user_provided_unit","total_fat_grams","total_fat_user_provided_unit") SELECT $1,((x0.v #>> '{energy,kcal}'))::numeric,((x0.v #>> '{energy,userProvidedUnit}'))::text,((x0.v #>> '{energyFromFat,kcal}'))::numeric,((x0.v #>> '{energyFromFat,userProvidedUnit}'))::text,((x0.v #>> '{food}'))::text,((x0.v #>> '{foodDisplayName}'))::text,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{mealType}'))::text,((x0.v #>> '{serving,amount}'))::numeric,((x0.v #>> '{serving,foodMeasurementUnit}'))::text,((x0.v #>> '{serving,foodMeasurementUnitDisplayName}'))::text,((x0.v #>> '{totalCarbohydrate,grams}'))::numeric,((x0.v #>> '{totalCarbohydrate,userProvidedUnit}'))::text,((x0.v #>> '{totalFat,grams}'))::numeric,((x0.v #>> '{totalFat,userProvidedUnit}'))::text FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.nutrition_logs_nutrients (record_id,ord0,"nutrient","quantity_grams","quantity_user_provided_unit") SELECT $1,x1.i-1,((x1.v #>> '{nutrient}'))::text,((x1.v #>> '{quantity,grams}'))::numeric,((x1.v #>> '{quantity,userProvidedUnit}'))::text FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{nutrients}','null'::jsonb)) WITH ORDINALITY x1(v,i)`}
	case "nutrition_logs_aggregates":
		target = new(NutritionLogsAggregates)
		queries = []string{`INSERT INTO health.nutrition_logs_aggregates (record_id,"energy_kcal_sum","energy_user_provided_unit_last","energy_from_fat_kcal_sum","energy_from_fat_user_provided_unit_last","total_carbohydrate_grams_sum","total_carbohydrate_user_provided_unit_last","total_fat_grams_sum","total_fat_user_provided_unit_last") SELECT $1,((x0.v #>> '{energy,kcalSum}'))::numeric,((x0.v #>> '{energy,userProvidedUnitLast}'))::text,((x0.v #>> '{energyFromFat,kcalSum}'))::numeric,((x0.v #>> '{energyFromFat,userProvidedUnitLast}'))::text,((x0.v #>> '{totalCarbohydrate,gramsSum}'))::numeric,((x0.v #>> '{totalCarbohydrate,userProvidedUnitLast}'))::text,((x0.v #>> '{totalFat,gramsSum}'))::numeric,((x0.v #>> '{totalFat,userProvidedUnitLast}'))::text FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.nutrition_logs_aggregates_nutrients (record_id,ord0,"nutrient","quantity_grams_sum","quantity_user_provided_unit_last") SELECT $1,x1.i-1,((x1.v #>> '{nutrient}'))::text,((x1.v #>> '{quantity,gramsSum}'))::numeric,((x1.v #>> '{quantity,userProvidedUnitLast}'))::text FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{nutrients}','null'::jsonb)) WITH ORDINALITY x1(v,i)`}
	case "oxygen_saturation_measurements":
		target = new(OxygenSaturationMeasurements)
		queries = []string{`INSERT INTO health.oxygen_saturation_measurements (record_id,"percentage","sample_time_civil_time_date_day","sample_time_civil_time_date_month","sample_time_civil_time_date_year","sample_time_civil_time_time_hours","sample_time_civil_time_time_minutes","sample_time_civil_time_time_nanos","sample_time_civil_time_time_seconds","sample_time_physical_time_ns","sample_time_physical_time","sample_time_utc_offset_ns") SELECT $1,((x0.v #>> '{percentage}'))::numeric,((x0.v #>> '{sampleTime,civilTime,date,day}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,month}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,year}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,hours}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,minutes}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,nanos}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{sampleTime,physicalTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{sampleTime,physicalTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{sampleTime,physicalTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{sampleTime,utcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "sleep_respiratory_rate_summaries":
		target = new(SleepRespiratoryRateSummaries)
		queries = []string{`INSERT INTO health.sleep_respiratory_rate_summaries (record_id,"deep_sleep_stats_breaths_per_minute","deep_sleep_stats_signal_to_noise","deep_sleep_stats_standard_deviation","full_sleep_stats_breaths_per_minute","full_sleep_stats_signal_to_noise","full_sleep_stats_standard_deviation","light_sleep_stats_breaths_per_minute","light_sleep_stats_signal_to_noise","light_sleep_stats_standard_deviation","rem_sleep_stats_breaths_per_minute","rem_sleep_stats_signal_to_noise","rem_sleep_stats_standard_deviation","sample_time_civil_time_date_day","sample_time_civil_time_date_month","sample_time_civil_time_date_year","sample_time_civil_time_time_hours","sample_time_civil_time_time_minutes","sample_time_civil_time_time_nanos","sample_time_civil_time_time_seconds","sample_time_physical_time_ns","sample_time_physical_time","sample_time_utc_offset_ns") SELECT $1,((x0.v #>> '{deepSleepStats,breathsPerMinute}'))::numeric,((x0.v #>> '{deepSleepStats,signalToNoise}'))::numeric,((x0.v #>> '{deepSleepStats,standardDeviation}'))::numeric,((x0.v #>> '{fullSleepStats,breathsPerMinute}'))::numeric,((x0.v #>> '{fullSleepStats,signalToNoise}'))::numeric,((x0.v #>> '{fullSleepStats,standardDeviation}'))::numeric,((x0.v #>> '{lightSleepStats,breathsPerMinute}'))::numeric,((x0.v #>> '{lightSleepStats,signalToNoise}'))::numeric,((x0.v #>> '{lightSleepStats,standardDeviation}'))::numeric,((x0.v #>> '{remSleepStats,breathsPerMinute}'))::numeric,((x0.v #>> '{remSleepStats,signalToNoise}'))::numeric,((x0.v #>> '{remSleepStats,standardDeviation}'))::numeric,((x0.v #>> '{sampleTime,civilTime,date,day}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,month}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,year}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,hours}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,minutes}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,nanos}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{sampleTime,physicalTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{sampleTime,physicalTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{sampleTime,physicalTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{sampleTime,utcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "running_vo2_max":
		target = new(RunningVo2Max)
		queries = []string{`INSERT INTO health.running_vo2_max (record_id,"run_vo2_max","sample_time_civil_time_date_day","sample_time_civil_time_date_month","sample_time_civil_time_date_year","sample_time_civil_time_time_hours","sample_time_civil_time_time_minutes","sample_time_civil_time_time_nanos","sample_time_civil_time_time_seconds","sample_time_physical_time_ns","sample_time_physical_time","sample_time_utc_offset_ns") SELECT $1,((x0.v #>> '{runVo2Max}'))::numeric,((x0.v #>> '{sampleTime,civilTime,date,day}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,month}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,year}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,hours}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,minutes}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,nanos}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{sampleTime,physicalTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{sampleTime,physicalTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{sampleTime,physicalTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{sampleTime,utcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "running_vo2_max_aggregates":
		target = new(RunningVo2MaxAggregates)
		queries = []string{`INSERT INTO health.running_vo2_max_aggregates (record_id,"rate_avg","rate_max","rate_min") SELECT $1,((x0.v #>> '{rateAvg}'))::numeric,((x0.v #>> '{rateMax}'))::numeric,((x0.v #>> '{rateMin}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "sedentary_periods":
		target = new(SedentaryPeriods)
		queries = []string{`INSERT INTO health.sedentary_periods (record_id,"interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns") SELECT $1,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "sedentary_periods_aggregates":
		target = new(SedentaryPeriodsAggregates)
		queries = []string{`INSERT INTO health.sedentary_periods_aggregates (record_id,"duration_sum_ns") SELECT $1,(trim(trailing 's' from (x0.v #>> '{durationSum}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "sleep_sessions":
		target = new(SleepSessions)
		queries = []string{`INSERT INTO health.sleep_sessions (record_id,"create_time_ns","create_time","interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns","metadata_external_id","metadata_main_sleep","metadata_manually_edited","metadata_nap","metadata_processed","metadata_stages_status","summary_minutes_after_wake_up","summary_minutes_asleep","summary_minutes_awake","summary_minutes_in_sleep_period","summary_minutes_to_fall_asleep","type","update_time_ns","update_time") SELECT $1,CASE WHEN (x0.v #>> '{createTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{createTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{createTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{metadata,externalId}'))::text,((x0.v #>> '{metadata,mainSleep}'))::boolean,((x0.v #>> '{metadata,manuallyEdited}'))::boolean,((x0.v #>> '{metadata,nap}'))::boolean,((x0.v #>> '{metadata,processed}'))::boolean,((x0.v #>> '{metadata,stagesStatus}'))::text,((x0.v #>> '{summary,minutesAfterWakeUp}'))::bigint,((x0.v #>> '{summary,minutesAsleep}'))::bigint,((x0.v #>> '{summary,minutesAwake}'))::bigint,((x0.v #>> '{summary,minutesInSleepPeriod}'))::bigint,((x0.v #>> '{summary,minutesToFallAsleep}'))::bigint,((x0.v #>> '{type}'))::text,CASE WHEN (x0.v #>> '{updateTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{updateTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{updateTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.sleep_sessions_out_of_bed_segments (record_id,ord0,"end_time_ns","end_time","end_utc_offset_ns","start_time_ns","start_time","start_utc_offset_ns") SELECT $1,x1.i-1,CASE WHEN (x1.v #>> '{endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x1.v #>> '{endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x1.v #>> '{startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x1.v #>> '{startUtcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{outOfBedSegments}','null'::jsonb)) WITH ORDINALITY x1(v,i)`, `INSERT INTO health.sleep_sessions_short_awakenings (record_id,ord0,"create_time_ns","create_time","end_time_ns","end_time","end_utc_offset_ns","start_time_ns","start_time","start_utc_offset_ns","type","update_time_ns","update_time") SELECT $1,x1.i-1,CASE WHEN (x1.v #>> '{createTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{createTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{createTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,CASE WHEN (x1.v #>> '{endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x1.v #>> '{endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x1.v #>> '{startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x1.v #>> '{startUtcOffset}'))::numeric*1000000000)::numeric,((x1.v #>> '{type}'))::text,CASE WHEN (x1.v #>> '{updateTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{updateTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{updateTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{shortAwakenings}','null'::jsonb)) WITH ORDINALITY x1(v,i)`, `INSERT INTO health.sleep_sessions_stages (record_id,ord0,"create_time_ns","create_time","end_time_ns","end_time","end_utc_offset_ns","start_time_ns","start_time","start_utc_offset_ns","type","update_time_ns","update_time") SELECT $1,x1.i-1,CASE WHEN (x1.v #>> '{createTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{createTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{createTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,CASE WHEN (x1.v #>> '{endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x1.v #>> '{endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x1.v #>> '{startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x1.v #>> '{startUtcOffset}'))::numeric*1000000000)::numeric,((x1.v #>> '{type}'))::text,CASE WHEN (x1.v #>> '{updateTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x1.v #>> '{updateTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x1.v #>> '{updateTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{stages}','null'::jsonb)) WITH ORDINALITY x1(v,i)`, `INSERT INTO health.sleep_sessions_summary_stages_summary (record_id,ord0,"count","minutes","type") SELECT $1,x1.i-1,((x1.v #>> '{count}'))::bigint,((x1.v #>> '{minutes}'))::bigint,((x1.v #>> '{type}'))::text FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{summary,stagesSummary}','null'::jsonb)) WITH ORDINALITY x1(v,i)`}
	case "step_counts":
		target = new(StepCounts)
		queries = []string{`INSERT INTO health.step_counts (record_id,"count","interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns") SELECT $1,((x0.v #>> '{count}'))::bigint,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "step_counts_aggregates":
		target = new(StepCountsAggregates)
		queries = []string{`INSERT INTO health.step_counts_aggregates (record_id,"count_sum") SELECT $1,((x0.v #>> '{countSum}'))::bigint FROM (SELECT $2::jsonb AS v) x0`}
	case "swim_lengths":
		target = new(SwimLengths)
		queries = []string{`INSERT INTO health.swim_lengths (record_id,"interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns","stroke_count","swim_stroke_type") SELECT $1,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{strokeCount}'))::bigint,((x0.v #>> '{swimStrokeType}'))::text FROM (SELECT $2::jsonb AS v) x0`}
	case "swim_lengths_aggregates":
		target = new(SwimLengthsAggregates)
		queries = []string{`INSERT INTO health.swim_lengths_aggregates (record_id,"stroke_count_sum") SELECT $1,((x0.v #>> '{strokeCountSum}'))::bigint FROM (SELECT $2::jsonb AS v) x0`}
	case "heart_rate_zone_durations":
		target = new(HeartRateZoneDurations)
		queries = []string{`INSERT INTO health.heart_rate_zone_durations (record_id,"heart_rate_zone_type","interval_civil_end_time_date_day","interval_civil_end_time_date_month","interval_civil_end_time_date_year","interval_civil_end_time_time_hours","interval_civil_end_time_time_minutes","interval_civil_end_time_time_nanos","interval_civil_end_time_time_seconds","interval_civil_start_time_date_day","interval_civil_start_time_date_month","interval_civil_start_time_date_year","interval_civil_start_time_time_hours","interval_civil_start_time_time_minutes","interval_civil_start_time_time_nanos","interval_civil_start_time_time_seconds","interval_end_time_ns","interval_end_time","interval_end_utc_offset_ns","interval_start_time_ns","interval_start_time","interval_start_utc_offset_ns") SELECT $1,((x0.v #>> '{heartRateZoneType}'))::text,((x0.v #>> '{interval,civilEndTime,date,day}'))::integer,((x0.v #>> '{interval,civilEndTime,date,month}'))::integer,((x0.v #>> '{interval,civilEndTime,date,year}'))::integer,((x0.v #>> '{interval,civilEndTime,time,hours}'))::integer,((x0.v #>> '{interval,civilEndTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilEndTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilEndTime,time,seconds}'))::integer,((x0.v #>> '{interval,civilStartTime,date,day}'))::integer,((x0.v #>> '{interval,civilStartTime,date,month}'))::integer,((x0.v #>> '{interval,civilStartTime,date,year}'))::integer,((x0.v #>> '{interval,civilStartTime,time,hours}'))::integer,((x0.v #>> '{interval,civilStartTime,time,minutes}'))::integer,((x0.v #>> '{interval,civilStartTime,time,nanos}'))::integer,((x0.v #>> '{interval,civilStartTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{interval,endTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,endTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,endTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,endUtcOffset}'))::numeric*1000000000)::numeric,CASE WHEN (x0.v #>> '{interval,startTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{interval,startTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{interval,startTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{interval,startUtcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "heart_rate_zone_durations_aggregates":
		target = new(HeartRateZoneDurationsAggregates)
		queries = []string{`INSERT INTO health.heart_rate_zone_durations_aggregates (record_id) SELECT $1 FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.heart_rate_zone_durations_aggregates_time_in_heart_rate_zones (record_id,ord0,"duration_ns","heart_rate_zone") SELECT $1,x1.i-1,(trim(trailing 's' from (x1.v #>> '{duration}'))::numeric*1000000000)::numeric,((x1.v #>> '{heartRateZone}'))::text FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{timeInHeartRateZones}','null'::jsonb)) WITH ORDINALITY x1(v,i)`}
	case "total_energy_expenditure_aggregates":
		target = new(TotalEnergyExpenditureAggregates)
		queries = []string{`INSERT INTO health.total_energy_expenditure_aggregates (record_id,"kcal_sum") SELECT $1,((x0.v #>> '{kcalSum}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "vo2_max_measurements":
		target = new(Vo2MaxMeasurements)
		queries = []string{`INSERT INTO health.vo2_max_measurements (record_id,"measurement_method","sample_time_civil_time_date_day","sample_time_civil_time_date_month","sample_time_civil_time_date_year","sample_time_civil_time_time_hours","sample_time_civil_time_time_minutes","sample_time_civil_time_time_nanos","sample_time_civil_time_time_seconds","sample_time_physical_time_ns","sample_time_physical_time","sample_time_utc_offset_ns","vo2_max") SELECT $1,((x0.v #>> '{measurementMethod}'))::text,((x0.v #>> '{sampleTime,civilTime,date,day}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,month}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,year}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,hours}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,minutes}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,nanos}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{sampleTime,physicalTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{sampleTime,physicalTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{sampleTime,physicalTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{sampleTime,utcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{vo2Max}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "weight_measurements":
		target = new(WeightMeasurements)
		queries = []string{`INSERT INTO health.weight_measurements (record_id,"notes","sample_time_civil_time_date_day","sample_time_civil_time_date_month","sample_time_civil_time_date_year","sample_time_civil_time_time_hours","sample_time_civil_time_time_minutes","sample_time_civil_time_time_nanos","sample_time_civil_time_time_seconds","sample_time_physical_time_ns","sample_time_physical_time","sample_time_utc_offset_ns","kilograms") SELECT $1,((x0.v #>> '{notes}'))::text,((x0.v #>> '{sampleTime,civilTime,date,day}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,month}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,year}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,hours}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,minutes}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,nanos}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{sampleTime,physicalTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{sampleTime,physicalTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{sampleTime,physicalTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{sampleTime,utcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{weightGrams}')::numeric/1000)::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "weight_measurements_aggregates":
		target = new(WeightMeasurementsAggregates)
		queries = []string{`INSERT INTO health.weight_measurements_aggregates (record_id,"weight_grams_avg") SELECT $1,((x0.v #>> '{weightGramsAvg}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "google_profile":
		target = new(GoogleProfile)
		queries = []string{`INSERT INTO health.google_profile (record_id,"age","auto_running_stride_length_mm","auto_walking_stride_length_mm","membership_start_date_day","membership_start_date_month","membership_start_date_year","name","user_configured_running_stride_length_mm","user_configured_walking_stride_length_mm") SELECT $1,((x0.v #>> '{age}'))::integer,((x0.v #>> '{autoRunningStrideLengthMm}'))::integer,((x0.v #>> '{autoWalkingStrideLengthMm}'))::integer,((x0.v #>> '{membershipStartDate,day}'))::integer,((x0.v #>> '{membershipStartDate,month}'))::integer,((x0.v #>> '{membershipStartDate,year}'))::integer,((x0.v #>> '{name}'))::text,((x0.v #>> '{userConfiguredRunningStrideLengthMm}'))::integer,((x0.v #>> '{userConfiguredWalkingStrideLengthMm}'))::integer FROM (SELECT $2::jsonb AS v) x0`}
	case "google_identity":
		target = new(GoogleIdentity)
		queries = []string{`INSERT INTO health.google_identity (record_id,"health_user_id","legacy_user_id","name") SELECT $1,((x0.v #>> '{healthUserId}'))::text,((x0.v #>> '{legacyUserId}'))::text,((x0.v #>> '{name}'))::text FROM (SELECT $2::jsonb AS v) x0`}
	case "google_settings":
		target = new(GoogleSettings)
		queries = []string{`INSERT INTO health.google_settings (record_id,"auto_stride_enabled","distance_unit","food_language_code","glucose_unit","height_unit","language_locale","name","stride_length_running_type","stride_length_walking_type","swim_unit","temperature_unit","time_zone","utc_offset_ns","water_unit","weight_unit") SELECT $1,((x0.v #>> '{autoStrideEnabled}'))::boolean,((x0.v #>> '{distanceUnit}'))::text,((x0.v #>> '{foodLanguageCode}'))::text,((x0.v #>> '{glucoseUnit}'))::text,((x0.v #>> '{heightUnit}'))::text,((x0.v #>> '{languageLocale}'))::text,((x0.v #>> '{name}'))::text,((x0.v #>> '{strideLengthRunningType}'))::text,((x0.v #>> '{strideLengthWalkingType}'))::text,((x0.v #>> '{swimUnit}'))::text,((x0.v #>> '{temperatureUnit}'))::text,((x0.v #>> '{timeZone}'))::text,(trim(trailing 's' from (x0.v #>> '{utcOffset}'))::numeric*1000000000)::numeric,((x0.v #>> '{waterUnit}'))::text,((x0.v #>> '{weightUnit}'))::text FROM (SELECT $2::jsonb AS v) x0`}
	case "google_paired_device":
		target = new(GooglePairedDevice)
		queries = []string{`INSERT INTO health.google_paired_device (record_id,"battery_level","battery_status","device_type","device_version","last_sync_time_ns","last_sync_time","mac_address","name") SELECT $1,((x0.v #>> '{batteryLevel}'))::integer,((x0.v #>> '{batteryStatus}'))::text,((x0.v #>> '{deviceType}'))::text,((x0.v #>> '{deviceVersion}'))::text,CASE WHEN (x0.v #>> '{lastSyncTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{lastSyncTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{lastSyncTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,((x0.v #>> '{macAddress}'))::text,((x0.v #>> '{name}'))::text FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.google_paired_device_features (record_id,ord0,"value") SELECT $1,x1.i-1,((x1.v #>> '{}'))::text FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{features}','null'::jsonb)) WITH ORDINALITY x1(v,i)`}
	case "google_irn_profile":
		target = new(GoogleIrnProfile)
		queries = []string{`INSERT INTO health.google_irn_profile (record_id,"enrollment_status","name","onboarding_status","update_time_ns","update_time") SELECT $1,((x0.v #>> '{enrollmentStatus}'))::boolean,((x0.v #>> '{name}'))::text,((x0.v #>> '{onboardingStatus}'))::boolean,CASE WHEN (x0.v #>> '{updateTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{updateTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{updateTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz FROM (SELECT $2::jsonb AS v) x0`}
	case "google_data_source":
		target = new(GoogleDataSource)
		queries = []string{`INSERT INTO health.google_data_source (record_id,"application_google_web_client_id","application_package_name","application_web_client_id","device_display_name","device_form_factor","device_manufacturer","platform","recording_method") SELECT $1,((x0.v #>> '{application,googleWebClientId}'))::text,((x0.v #>> '{application,packageName}'))::text,((x0.v #>> '{application,webClientId}'))::text,((x0.v #>> '{device,displayName}'))::text,((x0.v #>> '{device,formFactor}'))::text,((x0.v #>> '{device,manufacturer}'))::text,((x0.v #>> '{platform}'))::text,((x0.v #>> '{recordingMethod}'))::text FROM (SELECT $2::jsonb AS v) x0`}
	case "heart_rate_variability_personal_ranges":
		target = new(HeartRateVariabilityPersonalRanges)
		queries = []string{`INSERT INTO health.heart_rate_variability_personal_ranges (record_id,"average_heart_rate_variability_milliseconds_max","average_heart_rate_variability_milliseconds_min") SELECT $1,((x0.v #>> '{averageHeartRateVariabilityMillisecondsMax}'))::numeric,((x0.v #>> '{averageHeartRateVariabilityMillisecondsMin}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "resting_heart_rate_personal_ranges":
		target = new(RestingHeartRatePersonalRanges)
		queries = []string{`INSERT INTO health.resting_heart_rate_personal_ranges (record_id,"beats_per_minute_max","beats_per_minute_min") SELECT $1,((x0.v #>> '{beatsPerMinuteMax}'))::numeric,((x0.v #>> '{beatsPerMinuteMin}'))::numeric FROM (SELECT $2::jsonb AS v) x0`}
	case "skin_temperature_samples":
		target = new(SkinTemperatureSamples)
		queries = []string{`INSERT INTO health.skin_temperature_samples (record_id,"sample_time_civil_time_date_day","sample_time_civil_time_date_month","sample_time_civil_time_date_year","sample_time_civil_time_time_hours","sample_time_civil_time_time_minutes","sample_time_civil_time_time_nanos","sample_time_civil_time_time_seconds","sample_time_physical_time_ns","sample_time_physical_time","sample_time_utc_offset_ns") SELECT $1,((x0.v #>> '{sampleTime,civilTime,date,day}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,month}'))::integer,((x0.v #>> '{sampleTime,civilTime,date,year}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,hours}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,minutes}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,nanos}'))::integer,((x0.v #>> '{sampleTime,civilTime,time,seconds}'))::integer,CASE WHEN (x0.v #>> '{sampleTime,physicalTime}') IS NOT NULL THEN coalesce(right(rpad(substring((x0.v #>> '{sampleTime,physicalTime}') from '[.]([0-9]+)'),9,'0'),3)::integer,0) END,(regexp_replace((x0.v #>> '{sampleTime,physicalTime}'),'([.][0-9]{6})[0-9]+','\1'))::timestamptz,(trim(trailing 's' from (x0.v #>> '{sampleTime,utcOffset}'))::numeric*1000000000)::numeric FROM (SELECT $2::jsonb AS v) x0`, `INSERT INTO health.skin_temperature_samples_sensor_data (record_id,ord0,"metadata_measurement_location","metadata_measurement_state","metadata_sensor_type","temperature_celsius") SELECT $1,x1.i-1,((x1.v #>> '{metadata,measurementLocation}'))::text,((x1.v #>> '{metadata,measurementState}'))::text,((x1.v #>> '{metadata,sensorType}'))::text,((x1.v #>> '{temperatureCelsius}'))::numeric FROM (SELECT $2::jsonb AS v) x0 CROSS JOIN LATERAL jsonb_array_elements(nullif(x0.v #> '{sensorData}','null'::jsonb)) WITH ORDINALITY x1(v,i)`}
	default:
		return nil, errors.New("unknown kind")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return queries, d.Decode(target)
}
