import pandas as pd
import matplotlib.pyplot as plt

# Load and clean CSV
df = pd.read_csv("results.csv", skiprows=6)
df.columns = ['Name', 'sec/op', 'CI']
df = df.dropna(subset=['Name', 'sec/op'])
df['sec/op'] = pd.to_numeric(df['sec/op'], errors='coerce')
df['Threads'] = df['Name'].str.extract(r'-(\d+)-8')
df = df.dropna(subset=['Threads'])
df['Threads'] = df['Threads'].astype(int)
df = df.sort_values('Threads')

# Plot as bar chart
plt.figure(figsize=(10,6))
plt.bar(df['Threads'], df['sec/op'], color='skyblue')
plt.xlabel('Threads')
plt.ylabel('Seconds per operation (sec/op)')
plt.title('Benchmark: sec/op vs Threads')
plt.xticks(df['Threads'])  # show all thread numbers
plt.grid(axis='y', linestyle='--', alpha=0.7)
plt.tight_layout()
plt.savefig('benchmark_bar_chart.png')
plt.show()
