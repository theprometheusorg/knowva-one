#!/usr/bin/env python3
"""
Knowva One MCP Server Package

A Model Context Protocol server that provides access to the Knowva One knowledge management API.
"""

__version__ = "1.1.1"
__author__ = "Knowva One Team"
__description__ = "Knowva One MCP Server - Model Context Protocol server for Knowva One API"

from knowva_one_mcp_server import KnowvaOneClient, run

__all__ = ["KnowvaOneClient", "run"]
