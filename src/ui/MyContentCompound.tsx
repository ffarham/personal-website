import React from "react";
import { ContentCompound } from "../types/content";
import MyContentMolecule from "./MyContentMolecule";

interface MyContentCompoundProps {
    index: number; 
    maxCompounds: number;
    finished: boolean;
    compound: ContentCompound;
}

function MyContentCompound(props: MyContentCompoundProps) {
    const compound = props.compound

    const extraListItemCss = props.index === (props.maxCompounds-1) 
        ? "" 
        : "mb-8";
    const extraTimelineDotCss = "bg-" + compound?.colour;

    const stubbedTimeline = (props.index === 0) && props.finished 
        ? <div className="absolute w-3 h-1 bg-gray-500 rounded-full -start-1.5 border border-stone-50"/>
        : <></> 

    let subheadingHTML;
    if (typeof compound?.subheading === 'string') {
        subheadingHTML = (
            <time className="text-xs md:text-sm font-normal leading-none text-gray-500">
                {compound?.subheading}
            </time> 
        );
    } else {
        subheadingHTML = (
            <a
                href={ compound?.subheading?.link }
                target="_blank"
                rel="noopener noreferrer"
            >
                    { compound?.subheading?.text }
            </a>
        );
    }

    return (
        <li className={"ms-4 " + extraListItemCss}>
            {stubbedTimeline}
            <div className="flex flex-col gap-y-4">
                {compound?.molecules?.map((molecule, index) => <MyContentMolecule key={index} {...molecule}/>)}
                <div className="flex flex-col">
                    <span className="block text-sm md:text-base font-semibold">{ compound?.heading }</span>    
                    {subheadingHTML}
                </div>
            </div>
            <div className={"absolute w-3 h-3 " + extraTimelineDotCss + " rounded-full -start-1.5 border border-stone-50"}/>
        </li>
    );
}

export default MyContentCompound;