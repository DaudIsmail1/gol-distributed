import pandas as pd
import matplotlib.pyplot as plt

# Load CSV, skip the first malformed row
df = pd.read_csv("results.csv", skiprows=1)

# Drop the 'geomean' row
df = df[df['Unnamed: 0'] != 'geomean']

# Convert 'sec/op' to float
df['sec/op'] = df['sec/op'].astype(float)

# Optional: shorten benchmark labels for x-axis
df['Benchmark'] = df['Unnamed: 0'].str.split('-').str[1]  # gets '1', '2', etc.

# Plot bar chart
plt.figure(figsize=(12,6))
plt.bar(df['Benchmark'], df['sec/op'])
plt.xticks(rotation=90)
plt.ylabel('Time per operation (s)')
plt.xlabel('Benchmark run')
plt.title('Go Benchmark Results')
plt.tight_layout()
plt.show()
