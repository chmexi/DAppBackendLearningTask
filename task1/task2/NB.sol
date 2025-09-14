// SPDX-License-Identifier: MIT
pragma solidity ^0.8;

contract NBContract {
    mapping(address=>bool) public nbs;

    function isNB(address addr) public view returns(string memory) {
        if (nbs[addr] == true) {
            return string(unicode"辣是真的牛皮");
        }
        return string(unicode"辣其实一般");
    }

    function setNB(address addr) public {
        nbs[addr] = true;
    }
}