#!/usr/bin/env python3
"""
KNOWVA ONE MCP Server Package

A Model Context Protocol server that provides access to the KNOWVA ONE knowledge management API.
"""

__version__ = "1.1.1"
__author__ = "KNOWVA ONE Team"
__description__ = "KNOWVA ONE MCP Server - Model Context Protocol server for KNOWVA ONE API"

from knowva_one_mcp_server import KnowvaOneClient, run

__all__ = ["KnowvaOneClient", "run"]
