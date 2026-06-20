"""YakAI — YakCloud's AI services.

Python ONLY for the ML/LLM tier (docs/DECISIONS.md §1): infrastructure planning,
cost-optimization analysis, incident/log analysis, IaC generation, support automation,
and the machine-readable context the MCP server exposes as typed tools.

Tagged scope:ai / type:app / lang:python. Calls other capabilities only through the
gateway / capability ports — never another service's database.
"""

__all__ = ["__version__"]
__version__ = "0.0.0"
