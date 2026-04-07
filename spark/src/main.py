# FILE: spark/src/main.py
import sys
import os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from surge_processor import run_surge_pipeline

if __name__ == "__main__":
    run_surge_pipeline()
