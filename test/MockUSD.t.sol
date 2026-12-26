// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import {MockUSD} from "../src/MockUSD.sol";

contract MockUSDActor {
    function mint(MockUSD token, address to, uint256 amount) external {
        token.mint(to, amount);
    }

    function approve(MockUSD token, address spender, uint256 amount) external {
        token.approve(spender, amount);
    }
}

contract MockUSDTest {
    MockUSD private token;
    MockUSDActor private investor;

    function setUp() public {
        token = new MockUSD(address(this));
        investor = new MockUSDActor();
    }

    function testSixDecimalsAndNoInitialSupply() public view {
        require(token.decimals() == 6, "wrong decimals");
        require(keccak256(bytes(token.symbol())) == keccak256("MOCKUSD"), "wrong symbol");
        require(token.totalSupply() == 0, "unexpected initial supply");
        require(token.owner() == address(this), "wrong owner");
    }

    function testOwnerCanMintAndInvestorCanApprovePayment() public {
        uint256 amount = 20_000 * 1_000_000;
        token.mint(address(investor), amount);
        require(token.balanceOf(address(investor)) == amount, "wrong minted balance");

        investor.approve(token, address(this), amount);
        require(token.allowance(address(investor), address(this)) == amount, "wrong allowance");

        token.transferFrom(address(investor), address(this), amount);
        require(token.balanceOf(address(this)) == amount, "wrong received amount");
        require(token.balanceOf(address(investor)) == 0, "investor balance remains");
    }

    function testNonOwnerCannotMint() public {
        (bool success,) =
            address(investor).call(abi.encodeCall(MockUSDActor.mint, (token, address(investor), 1_000_000)));
        require(!success, "non-owner minted");
        require(token.totalSupply() == 0, "supply changed");
    }
}
