package service

func DefaultTopologyJSON() string {
	return `{
  "revision": "bio-lab-layout-v1",
  "zones": [
    {
      "id": "suite-a",
      "name": "Containment Suite A",
      "rooms": [
        {"id": "a-airlock", "name": "Personnel Airlock A", "target_pressure_pa": -8},
        {"id": "a-lab", "name": "Primary Laboratory A", "target_pressure_pa": -18},
        {"id": "a-decon", "name": "Decontamination Chamber A", "target_pressure_pa": -28}
      ],
      "prerequisites": ["pressure:stable", "filter:available", "doors:closed"]
    },
    {
      "id": "suite-b",
      "name": "Containment Suite B",
      "rooms": [
        {"id": "b-airlock", "name": "Personnel Airlock B", "target_pressure_pa": -7},
        {"id": "b-lab", "name": "Primary Laboratory B", "target_pressure_pa": -17},
        {"id": "b-decon", "name": "Decontamination Chamber B", "target_pressure_pa": -27}
      ],
      "prerequisites": ["pressure:stable", "filter:available", "doors:closed"]
    }
  ]
}`
}
