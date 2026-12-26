// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import {ERC20} from "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";

/// @notice Fictitious payment token for the capital calls demo.
/// @dev Amounts are expressed in base units: 1 MockUSD = 1_000_000 units.
contract MockUSD is ERC20, Ownable {
    constructor(address initialOwner) ERC20("Mock USD", "MOCKUSD") Ownable(initialOwner) {}

    function decimals() public pure override returns (uint8) {
        return 6;
    }

    /// @notice Mints fictitious balance for the demo; amount is in base units.
    function mint(address to, uint256 amount) external onlyOwner {
        _mint(to, amount);
    }
}
